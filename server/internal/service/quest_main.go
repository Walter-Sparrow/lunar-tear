package service

import (
	"context"
	"fmt"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/questflow"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type QuestServiceServer struct {
	pb.UnimplementedQuestServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewQuestServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *QuestServiceServer {
	if holder == nil {
		panic("runtime holder is required")
	}
	return &QuestServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *QuestServiceServer) UpdateMainFlowSceneProgress(ctx context.Context, req *pb.UpdateMainFlowSceneProgressRequest) (*pb.UpdateMainFlowSceneProgressResponse, error) {
	log.Printf("[QuestService] UpdateMainFlowSceneProgress: questSceneId=%d", req.QuestSceneId)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleMainFlowSceneProgress(user, req.QuestSceneId, gametime.NowMillis())
	})
	if err != nil {
		return nil, fmt.Errorf("quest update main flow scene progress: %w", err)
	}

	return &pb.UpdateMainFlowSceneProgressResponse{}, nil
}

func (s *QuestServiceServer) UpdateReplayFlowSceneProgress(ctx context.Context, req *pb.UpdateReplayFlowSceneProgressRequest) (*pb.UpdateReplayFlowSceneProgressResponse, error) {
	log.Printf("[QuestService] UpdateReplayFlowSceneProgress: questSceneId=%d", req.QuestSceneId)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleReplayFlowSceneProgress(user, req.QuestSceneId, gametime.NowMillis())
	})
	if err != nil {
		return nil, fmt.Errorf("quest update replay flow scene progress: %w", err)
	}

	return &pb.UpdateReplayFlowSceneProgressResponse{}, nil
}

func (s *QuestServiceServer) UpdateMainQuestSceneProgress(ctx context.Context, req *pb.UpdateMainQuestSceneProgressRequest) (*pb.UpdateMainQuestSceneProgressResponse, error) {
	log.Printf("[QuestService] UpdateMainQuestSceneProgress: questSceneId=%d", req.QuestSceneId)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleMainQuestSceneProgress(user, req.QuestSceneId)
	})
	if err != nil {
		return nil, fmt.Errorf("quest update main quest scene progress: %w", err)
	}

	return &pb.UpdateMainQuestSceneProgressResponse{}, nil
}

func (s *QuestServiceServer) StartMainQuest(ctx context.Context, req *pb.StartMainQuestRequest) (*pb.StartMainQuestResponse, error) {
	log.Printf("[QuestService] StartMainQuest: questId=%d isMainFlow=%v isReplayFlow=%v isBattleOnly=%v maxAutoOrbitCount=%d",
		req.QuestId, req.IsMainFlow, req.IsReplayFlow, req.IsBattleOnly, req.MaxAutoOrbitCount)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		if req.IsReplayFlow {
			engine.HandleQuestStartReplay(user, req.QuestId, req.IsBattleOnly, req.UserDeckNumber, nowMillis)
		} else {
			engine.HandleQuestStart(user, req.QuestId, req.IsBattleOnly, req.IsMainFlow, req.UserDeckNumber, nowMillis)
		}
		startAutoOrbit(user, model.QuestTypeMain, 0, req.QuestId, req.MaxAutoOrbitCount, nowMillis)
		addCageValues(user, req.CageMeasurableValues, nowMillis)
	})
	if err != nil {
		return nil, fmt.Errorf("quest start main quest: %w", err)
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

	return &pb.StartMainQuestResponse{
		BattleDropReward: pbDrops,
	}, nil
}

func emptyAutoOrbitReward() *pb.QuestAutoOrbitResult {
	return &pb.QuestAutoOrbitResult{
		DropReward:               []*pb.QuestReward{},
		UserStatusCampaignReward: []*pb.QuestReward{},
	}
}

func autoOrbitDropsToProto(drops []store.AutoOrbitDropEntry) []*pb.QuestReward {
	out := make([]*pb.QuestReward, len(drops))
	for i, d := range drops {
		out[i] = &pb.QuestReward{
			PossessionType: d.PossessionType,
			PossessionId:   d.PossessionId,
			Count:          d.Count,
			IsAutoSale:     d.IsAutoSale,
		}
	}
	return out
}

func toProtoRewards(grants []questflow.RewardGrant) []*pb.QuestReward {
	if len(grants) == 0 {
		return []*pb.QuestReward{}
	}
	out := make([]*pb.QuestReward, len(grants))
	for i, g := range grants {
		out[i] = &pb.QuestReward{
			PossessionType: int32(g.PossessionType),
			PossessionId:   g.PossessionId,
			Count:          g.Count,
			IsAutoSale:     g.IsAutoSale,
		}
	}
	return out
}

func (s *QuestServiceServer) FinishMainQuest(ctx context.Context, req *pb.FinishMainQuestRequest) (*pb.FinishMainQuestResponse, error) {
	log.Printf("[QuestService] FinishMainQuest: questId=%d isMainFlow=%v isRetired=%v isAnnihilated=%v isAutoOrbit=%v storySkipType=%d",
		req.QuestId, req.IsMainFlow, req.IsRetired, req.IsAnnihilated, req.IsAutoOrbit, req.StorySkipType)

	nowMillis := gametime.NowMillis()
	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	var outcome questflow.FinishOutcome
	var endedDrops []store.AutoOrbitDropEntry
	var loopEnded bool
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		outcome = engine.HandleQuestFinish(user, req.QuestId, req.IsRetired, req.IsAnnihilated, nowMillis)
		endedDrops, loopEnded = finishAutoOrbit(user, req.IsAutoOrbit, req.IsRetired, req.IsAnnihilated, model.QuestTypeMain, 0, req.QuestId, nowMillis, outcome.DropRewards)
		if req.IsAnnihilated {
			store.AddPlayHistory(user, model.PlayHistoryTypePartyEliminated, 1, nowMillis)
		}
		if req.IsRetired {
			store.AddPlayHistory(user, model.PlayHistoryTypeQuestBattlesRetired, 1, nowMillis)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("quest finish main quest: %w", err)
	}

	autoOrbitReward := emptyAutoOrbitReward()
	if loopEnded {
		autoOrbitReward.DropReward = autoOrbitDropsToProto(endedDrops)
	}

	return &pb.FinishMainQuestResponse{
		DropReward:                      toProtoRewards(outcome.DropRewards),
		FirstClearReward:                toProtoRewards(outcome.FirstClearRewards),
		MissionClearReward:              toProtoRewards(outcome.MissionClearRewards),
		MissionClearCompleteReward:      toProtoRewards(outcome.MissionClearCompleteRewards),
		AutoOrbitResult:                 []*pb.QuestReward{},
		IsBigWin:                        outcome.IsBigWin,
		BigWinClearedQuestMissionIdList: outcome.BigWinClearedQuestMissionIds,
		ReplayFlowFirstClearReward:      toProtoRewards(outcome.ReplayFlowFirstClearRewards),
		UserStatusCampaignReward:        []*pb.QuestReward{},
		AutoOrbitReward:                 autoOrbitReward,
	}, nil
}

func (s *QuestServiceServer) RestartMainQuest(ctx context.Context, req *pb.RestartMainQuestRequest) (*pb.RestartMainQuestResponse, error) {
	log.Printf("[QuestService] RestartMainQuest: questId=%d isMainFlow=%v", req.QuestId, req.IsMainFlow)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	var deckNumber int32
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		engine.HandleQuestRestart(user, req.QuestId, gametime.NowMillis())
		deckNumber = user.Quests[req.QuestId].UserDeckNumber
	})
	if err != nil {
		return nil, fmt.Errorf("quest restart main quest: %w", err)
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

	return &pb.RestartMainQuestResponse{
		BattleDropReward: pbDrops,
		DeckNumber:       deckNumber,
	}, nil
}

func (s *QuestServiceServer) FinishAutoOrbit(ctx context.Context, req *emptypb.Empty) (*pb.FinishAutoOrbitResponse, error) {
	log.Printf("[QuestService] FinishAutoOrbit")
	userId := CurrentUserId(ctx, s.users, s.sessions)
	var drops []store.AutoOrbitDropEntry
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		drops = consumeAutoOrbitRewards(user)
	})
	if err != nil {
		return nil, fmt.Errorf("quest finish auto orbit: %w", err)
	}
	pbDrops := make([]*pb.QuestReward, len(drops))
	for i, d := range drops {
		pbDrops[i] = &pb.QuestReward{
			PossessionType: d.PossessionType,
			PossessionId:   d.PossessionId,
			Count:          d.Count,
		}
	}
	return &pb.FinishAutoOrbitResponse{
		AutoOrbitResult: []*pb.QuestReward{},
		AutoOrbitReward: &pb.QuestAutoOrbitResult{
			DropReward:               pbDrops,
			UserStatusCampaignReward: []*pb.QuestReward{},
		},
	}, nil
}

func (s *QuestServiceServer) SkipQuest(ctx context.Context, req *pb.SkipQuestRequest) (*pb.SkipQuestResponse, error) {
	log.Printf("[QuestService] SkipQuest: questId=%d skipCount=%d useEffectItems=%d", req.QuestId, req.SkipCount, len(req.UseEffectItem))

	skips := []*pb.SkipQuestInfo{{
		QuestId:        req.QuestId,
		QuestType:      req.QuestType,
		QuestChapterId: req.QuestChapterId,
		SkipCount:      req.SkipCount,
	}}
	drops, err := s.skipQuests(ctx, skips, req.UserDeckNumber, req.UseEffectItem)
	if err != nil {
		return nil, err
	}

	return &pb.SkipQuestResponse{
		DropReward:               toProtoRewards(drops),
		UserStatusCampaignReward: []*pb.QuestReward{},
	}, nil
}

func (s *QuestServiceServer) SkipQuestBulk(ctx context.Context, req *pb.SkipQuestBulkRequest) (*pb.SkipQuestBulkResponse, error) {
	log.Printf("[QuestService] SkipQuestBulk: quests=%d useEffectItems=%d", len(req.SkipQuestInfo), len(req.UseEffectItem))

	drops, err := s.skipQuests(ctx, req.SkipQuestInfo, req.UserDeckNumber, req.UseEffectItem)
	if err != nil {
		return nil, err
	}

	return &pb.SkipQuestBulkResponse{
		DropReward:               toProtoRewards(drops),
		UserStatusCampaignReward: []*pb.QuestReward{},
	}, nil
}

func (s *QuestServiceServer) skipQuests(ctx context.Context, skips []*pb.SkipQuestInfo, userDeckNumber int32, items []*pb.UseEffectItem) ([]questflow.RewardGrant, error) {
	nowMillis := gametime.NowMillis()
	cat := s.holder.Get()
	userId := CurrentUserId(ctx, s.users, s.sessions)

	var drops []questflow.RewardGrant
	var rejected model.NetworkMessageCode
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		drops, rejected = trySkipQuests(cat, user, skips, userDeckNumber, items, nowMillis)
	})
	if err != nil {
		return nil, fmt.Errorf("quest skip quest: %w", err)
	}
	if rejected != 0 {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, rejected)
	}

	return drops, nil
}

func trySkipQuests(cat *runtime.Catalogs, user *store.UserState, skips []*pb.SkipQuestInfo, userDeckNumber int32, items []*pb.UseEffectItem, nowMillis int64) ([]questflow.RewardGrant, model.NetworkMessageCode) {
	if len(skips) == 0 || !canUseEffectItems(user, items) {
		return nil, model.NetworkMessageCodeProcessFailed
	}

	probe := store.CloneUserState(*user)
	if _, rejected := applyQuestSkips(cat, &probe, skips, userDeckNumber, items, nowMillis); rejected != 0 {
		return nil, rejected
	}

	return applyQuestSkips(cat, user, skips, userDeckNumber, items, nowMillis)
}

func applyQuestSkips(cat *runtime.Catalogs, user *store.UserState, skips []*pb.SkipQuestInfo, userDeckNumber int32, items []*pb.UseEffectItem, nowMillis int64) ([]questflow.RewardGrant, model.NetworkMessageCode) {
	engine := cat.QuestHandler
	useEffectItems(cat, user, items, nowMillis)

	var drops []questflow.RewardGrant
	for _, skip := range skips {
		questType := model.QuestType(skip.QuestType)
		if rejected := engine.CheckQuestSkip(user, skip.QuestId, questType, skip.QuestChapterId, skip.SkipCount, nowMillis); rejected != 0 {
			return nil, rejected
		}

		outcome := engine.HandleQuestSkip(user, skip.QuestId, questType, skip.QuestChapterId, userDeckNumber, skip.SkipCount, nowMillis)
		drops = append(drops, outcome.DropRewards...)
	}

	return drops, 0
}

func useEffectItems(cat *runtime.Catalogs, user *store.UserState, items []*pb.UseEffectItem, nowMillis int64) {
	for _, item := range items {
		useEffectItem(cat, user, item.ConsumableItemId, item.Count, nowMillis)
	}
}

func canUseEffectItems(user *store.UserState, items []*pb.UseEffectItem) bool {
	needed := map[int32]int32{}
	for _, item := range items {
		if item.Count < 0 {
			return false
		}
		needed[item.ConsumableItemId] += item.Count
	}

	for itemId, count := range needed {
		if !store.HasPossession(user, model.PossessionTypeConsumableItem, itemId, count) {
			return false
		}
	}

	return true
}

func (s *QuestServiceServer) SetRoute(ctx context.Context, req *pb.SetRouteRequest) (*pb.SetRouteResponse, error) {
	log.Printf("[QuestService] SetRoute: mainQuestRouteId=%d", req.MainQuestRouteId)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		user.MainQuest.CurrentMainQuestRouteId = req.MainQuestRouteId
		if seasonId, ok := engine.SeasonIdByRouteId[req.MainQuestRouteId]; ok {
			user.MainQuest.MainQuestSeasonId = seasonId
		}
		now := gametime.NowMillis()
		user.PortalCageStatus.IsCurrentProgress = false
		user.PortalCageStatus.LatestVersion = now
		if user.SideStoryActiveProgress.CurrentSideStoryQuestId != 0 {
			user.SideStoryActiveProgress = store.SideStoryActiveProgress{
				LatestVersion: now,
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("quest set route: %w", err)
	}

	return &pb.SetRouteResponse{}, nil
}

func (s *QuestServiceServer) SetQuestSceneChoice(ctx context.Context, req *pb.SetQuestSceneChoiceRequest) (*pb.SetQuestSceneChoiceResponse, error) {
	log.Printf("[QuestService] SetQuestSceneChoice: questSceneId=%d choiceNumber=%d questFlowType=%d",
		req.QuestSceneId, req.ChoiceNumber, req.QuestFlowType)

	engine := s.holder.Get().QuestHandler
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	known := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		known = engine.HandleSceneChoice(user, req.QuestSceneId, model.QuestFlowType(req.QuestFlowType), req.ChoiceNumber, nowMillis)
	})
	if err != nil {
		return nil, fmt.Errorf("quest set quest scene choice: %w", err)
	}
	if !known {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.SetQuestSceneChoiceResponse{}, nil
}

func (s *QuestServiceServer) ResetLimitContentQuestProgress(ctx context.Context, req *pb.ResetLimitContentQuestProgressRequest) (*pb.ResetLimitContentQuestProgressResponse, error) {
	log.Printf("[QuestService] ResetLimitContentQuestProgress: eventQuestChapterId=%d questId=%d",
		req.EventQuestChapterId, req.QuestId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		if _, exists := user.SideStoryQuests[req.QuestId]; exists {
			user.SideStoryQuests[req.QuestId] = store.SideStoryQuestProgress{
				HeadSideStoryQuestSceneId: 0,
				SideStoryQuestStateType:   model.SideStoryQuestStateUnknown,
				LatestVersion:             nowMillis,
			}
		}

		delete(user.QuestLimitContentStatus, req.QuestId)

		if user.SideStoryActiveProgress.CurrentSideStoryQuestId == req.QuestId {
			user.SideStoryActiveProgress = store.SideStoryActiveProgress{
				LatestVersion: nowMillis,
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("quest reset limit content quest progress: %w", err)
	}

	return &pb.ResetLimitContentQuestProgressResponse{}, nil
}

func (s *QuestServiceServer) SetAutoSaleSetting(ctx context.Context, req *pb.SetAutoSaleSettingRequest) (*pb.SetAutoSaleSettingResponse, error) {
	log.Printf("[QuestService] SetAutoSaleSetting: items=%d", len(req.AutoSaleSettingItem))

	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		user.AutoSaleSettings = make(map[int32]store.AutoSaleSettingState, len(req.AutoSaleSettingItem))
		for itemType, itemValue := range req.AutoSaleSettingItem {
			user.AutoSaleSettings[itemType] = store.AutoSaleSettingState{
				PossessionAutoSaleItemType:  itemType,
				PossessionAutoSaleItemValue: itemValue,
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("quest set auto sale setting: %w", err)
	}

	return &pb.SetAutoSaleSettingResponse{}, nil
}
