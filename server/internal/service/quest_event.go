package service

import (
	"context"
	"fmt"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/questflow"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

func (s *QuestServiceServer) StartEventQuest(ctx context.Context, req *pb.StartEventQuestRequest) (*pb.StartEventQuestResponse, error) {
	log.Printf("[QuestService] StartEventQuest: chapterId=%d questId=%d isBattleOnly=%v maxAutoOrbitCount=%d",
		req.EventQuestChapterId, req.QuestId, req.IsBattleOnly, req.MaxAutoOrbitCount)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleEventQuestStart(user, req.EventQuestChapterId, req.QuestId, req.IsBattleOnly, req.UserDeckNumber, nowMillis)
		startAutoOrbit(user, model.QuestTypeEvent, req.EventQuestChapterId, req.QuestId, req.MaxAutoOrbitCount, nowMillis)
	})
	if err != nil {
		return nil, fmt.Errorf("quest start event quest: %w", err)
	}

	drops := engine.BattleDropRewards(req.QuestId)
	pbDrops := make([]*pb.BattleDropReward, len(drops))
	for i, d := range drops {
		pbDrops[i] = &pb.BattleDropReward{
			QuestSceneId:         d.QuestSceneId,
			BattleDropCategoryId: d.BattleDropCategoryId,
			BattleDropEffectId:   1,
		}
	}

	return &pb.StartEventQuestResponse{
		BattleDropReward: pbDrops,
	}, nil
}

func (s *QuestServiceServer) FinishEventQuest(ctx context.Context, req *pb.FinishEventQuestRequest) (*pb.FinishEventQuestResponse, error) {
	log.Printf("[QuestService] FinishEventQuest: chapterId=%d questId=%d isRetired=%v isAnnihilated=%v isAutoOrbit=%v",
		req.EventQuestChapterId, req.QuestId, req.IsRetired, req.IsAnnihilated, req.IsAutoOrbit)

	nowMillis := gametime.NowMillis()
	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	var outcome questflow.FinishOutcome
	var endedDrops []store.AutoOrbitDropEntry
	var loopEnded bool
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		outcome = engine.HandleEventQuestFinish(user, req.EventQuestChapterId, req.QuestId, req.IsRetired, req.IsAnnihilated, nowMillis)
		endedDrops, loopEnded = finishAutoOrbit(user, req.IsAutoOrbit, req.IsRetired, req.IsAnnihilated, model.QuestTypeEvent, req.EventQuestChapterId, req.QuestId, nowMillis, outcome.DropRewards)
		if req.IsAnnihilated {
			store.AddPlayHistory(user, model.PlayHistoryTypePartyEliminated, 1, nowMillis)
		}
		if req.IsRetired {
			store.AddPlayHistory(user, model.PlayHistoryTypeQuestBattlesRetired, 1, nowMillis)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("quest finish event quest: %w", err)
	}

	autoOrbitReward := emptyAutoOrbitReward()
	if loopEnded {
		autoOrbitReward.DropReward = autoOrbitDropsToProto(endedDrops)
	}

	return &pb.FinishEventQuestResponse{
		DropReward:                      toProtoRewards(outcome.DropRewards),
		FirstClearReward:                toProtoRewards(outcome.FirstClearRewards),
		MissionClearReward:              toProtoRewards(outcome.MissionClearRewards),
		MissionClearCompleteReward:      toProtoRewards(outcome.MissionClearCompleteRewards),
		AutoOrbitResult:                 []*pb.QuestReward{},
		IsBigWin:                        outcome.IsBigWin,
		BigWinClearedQuestMissionIdList: outcome.BigWinClearedQuestMissionIds,
		UserStatusCampaignReward:        []*pb.QuestReward{},
		AutoOrbitReward:                 autoOrbitReward,
	}, nil
}

func (s *QuestServiceServer) RestartEventQuest(ctx context.Context, req *pb.RestartEventQuestRequest) (*pb.RestartEventQuestResponse, error) {
	log.Printf("[QuestService] RestartEventQuest: chapterId=%d questId=%d", req.EventQuestChapterId, req.QuestId)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleEventQuestRestart(user, req.EventQuestChapterId, req.QuestId, gametime.NowMillis())
	})
	if err != nil {
		return nil, fmt.Errorf("quest restart event quest: %w", err)
	}

	return &pb.RestartEventQuestResponse{
		BattleDropReward: []*pb.BattleDropReward{},
	}, nil
}

func (s *QuestServiceServer) UpdateEventQuestSceneProgress(ctx context.Context, req *pb.UpdateEventQuestSceneProgressRequest) (*pb.UpdateEventQuestSceneProgressResponse, error) {
	log.Printf("[QuestService] UpdateEventQuestSceneProgress: questSceneId=%d", req.QuestSceneId)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleEventQuestSceneProgress(user, req.QuestSceneId, gametime.NowMillis())
	})
	if err != nil {
		return nil, fmt.Errorf("quest update event quest scene progress: %w", err)
	}

	return &pb.UpdateEventQuestSceneProgressResponse{}, nil
}

func (s *QuestServiceServer) StartGuerrillaFreeOpen(ctx context.Context, req *emptypb.Empty) (*pb.StartGuerrillaFreeOpenResponse, error) {
	log.Printf("[QuestService] StartGuerrillaFreeOpen")

	cat := s.holder.Get()
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	open, ok := cat.Quest.GuerrillaFreeOpenAt(nowMillis)
	if !ok {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	var chargeErr error
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		resetGuerrillaDailyCount(user, nowMillis)
		if user.GuerrillaFreeOpen.DailyOpenedCount >= open.DailyOpenMaxCount {
			if chargeErr = store.DeductPrice(user, model.PriceTypeGem, 0, cat.GameConfig.NecessaryGemCountForGuerrillaOpen); chargeErr != nil {
				return
			}
		}

		user.GuerrillaFreeOpen.StartDatetime = nowMillis
		user.GuerrillaFreeOpen.OpenMinutes = open.OpenMinutes
		user.GuerrillaFreeOpen.DailyOpenedCount++
		user.GuerrillaFreeOpen.LatestVersion = nowMillis
	})
	if err != nil {
		return nil, fmt.Errorf("start guerrilla free open: %w", err)
	}
	if chargeErr != nil {
		log.Printf("[QuestService] StartGuerrillaFreeOpen: %v", chargeErr)
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeNotEnoughGem)
	}

	return &pb.StartGuerrillaFreeOpenResponse{}, nil
}

// The client reads DailyOpenedCount as stored, without any time check.
func resetGuerrillaDailyCount(user *store.UserState, nowMillis int64) {
	open := &user.GuerrillaFreeOpen
	if open.DailyOpenedCount > 0 && open.StartDatetime < gametime.StartOfDayMillisAt(nowMillis) {
		open.DailyOpenedCount = 0
		open.LatestVersion = nowMillis
	}
}
