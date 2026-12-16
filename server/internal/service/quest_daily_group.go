package service

import (
	"context"
	"fmt"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

func dailyGroupRewardClaimable(user *store.UserState, questIds []int32, nowMillis int64) bool {
	dayStart := gametime.StartOfDayMillisAt(nowMillis)
	if user.DailyGroupReward.LastRewardReceiveDatetime >= dayStart {
		return false
	}

	if len(questIds) == 0 {
		return false
	}

	for _, questId := range questIds {
		quest := user.Quests[questId]
		if quest.DailyClearCount < model.LimitDailyQuestClearableCount || quest.LastClearDatetime < dayStart {
			return false
		}
	}

	return true
}

func (s *QuestServiceServer) ReceiveDailyQuestGroupCompleteReward(ctx context.Context, _ *emptypb.Empty) (*pb.ReceiveDailyQuestGroupCompleteRewardResponse, error) {
	log.Printf("[QuestService] ReceiveDailyQuestGroupCompleteReward")

	cat := s.holder.Get()
	daily := cat.QuestHandler.DailyQuests
	granter := cat.QuestHandler.Granter

	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	group, ok := daily.GroupAt(nowMillis)
	if !ok {
		log.Printf("[QuestService] ReceiveDailyQuestGroupCompleteReward: no single daily group within its period")
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}
	questIds := daily.QuestIdsAt(group, nowMillis)

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		if !dailyGroupRewardClaimable(user, questIds, nowMillis) {
			rejected = true
			return
		}

		rewards := daily.RewardsOf(group)
		for _, reward := range rewards {
			granter.GrantFull(user, model.PossessionType(reward.PossessionType), reward.PossessionId, reward.Count, nowMillis)
		}

		user.DailyGroupReward = store.DailyGroupRewardState{
			LastRewardReceiveEventQuestDailyGroupId: group.EventQuestDailyGroupId,
			LastRewardReceiveDatetime:               nowMillis,
			LatestVersion:                           nowMillis,
		}

		log.Printf("[QuestService] ReceiveDailyQuestGroupCompleteReward: group=%d quests=%v granted %d reward row(s)",
			group.EventQuestDailyGroupId, questIds, len(rewards))
	})
	if err != nil {
		return nil, fmt.Errorf("quest receive daily quest group complete reward: %w", err)
	}
	if rejected {
		log.Printf("[QuestService] ReceiveDailyQuestGroupCompleteReward: rejected group=%d quests=%v", group.EventQuestDailyGroupId, questIds)
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.ReceiveDailyQuestGroupCompleteRewardResponse{}, nil
}
