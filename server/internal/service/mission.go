package service

import (
	"context"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/missionflow"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type MissionServiceServer struct {
	pb.UnimplementedMissionServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewMissionServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *MissionServiceServer {
	return &MissionServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *MissionServiceServer) ReceiveMissionRewardsById(ctx context.Context, req *pb.ReceiveMissionRewardsByIdRequest) (*pb.ReceiveMissionRewardsResponse, error) {
	log.Printf("[MissionService] ReceiveMissionRewardsById: missionIds=%v", req.MissionId)

	cat := s.holder.Get()
	userId := CurrentUserId(ctx, s.users, s.sessions)
	now := gametime.Now()
	nowMillis := now.UnixMilli()

	resp := &pb.ReceiveMissionRewardsResponse{}

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		for _, claim := range cat.Mission.PlanClaims(user, req.MissionId, now) {
			for _, reward := range claim.Rewards {
				received, overflow := receiveMissionReward(cat, user, reward, nowMillis)
				if received > 0 {
					resp.ReceivedPossession = append(resp.ReceivedPossession, toMissionReward(reward, received))
				}
				if overflow > 0 {
					resp.OverflowPossession = append(resp.OverflowPossession, toMissionReward(reward, overflow))
				}
			}

			missionflow.MarkReceived(user, claim.MissionId, now)
		}
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func receiveMissionReward(cat *runtime.Catalogs, user *store.UserState, reward masterdata.EntityMMissionReward, nowMillis int64) (received, overflow int32) {
	if model.PossessionType(reward.PossessionType) == model.PossessionTypeMissionPassPoint {
		return cat.Mission.AddPassPoints(user, reward.PossessionId, reward.Count, cat.GameConfig.PossessionCountLimitMissionPassPoint, nowMillis), 0
	}

	return grantMissionReward(cat, user, reward, nowMillis)
}

func grantMissionReward(cat *runtime.Catalogs, user *store.UserState, reward masterdata.EntityMMissionReward, nowMillis int64) (received, overflow int32) {
	possessionType := model.PossessionType(reward.PossessionType)
	granter := cat.QuestHandler.Granter

	if !isCountedEquipment(possessionType) {
		if !granter.GrantFull(user, possessionType, reward.PossessionId, reward.Count, nowMillis) {
			return 0, 0
		}

		return reward.Count, 0
	}

	room, _ := possessionRoom(user, cat.GameConfig, possessionType)
	received, overflow = splitByRoom(reward.Count, room)

	for range received {
		granter.GrantFull(user, possessionType, reward.PossessionId, 1, nowMillis)
	}
	for range overflow {
		addGift(user, reward.PossessionType, reward.PossessionId, 1, model.GiftTextIdPossessionLimitOverflow, nowMillis)
	}

	return received, overflow
}

func splitByRoom(count, room int32) (received, overflow int32) {
	received = max(min(count, room), 0)

	return received, count - received
}

func (s *MissionServiceServer) ReceiveMissionPassRewards(ctx context.Context, req *pb.ReceiveMissionPassRewardsRequest) (*pb.ReceiveMissionPassRewardsResponse, error) {
	log.Printf("[MissionService] ReceiveMissionPassRewards: missionPassId=%d", req.MissionPassId)

	cat := s.holder.Get()
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	resp := &pb.ReceiveMissionPassRewardsResponse{}

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		for _, reward := range cat.Mission.ReceivePassRewards(user, req.MissionPassId, nowMillis) {
			received, overflow := grantMissionReward(cat, user, reward, nowMillis)
			if received > 0 {
				resp.ReceivedPossession = append(resp.ReceivedPossession, toMissionPassReward(reward, received))
			}
			if overflow > 0 {
				resp.OverflowPossession = append(resp.OverflowPossession, toMissionPassReward(reward, overflow))
			}
		}
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func toMissionPassReward(reward masterdata.EntityMMissionReward, count int32) *pb.MissionPassReward {
	return &pb.MissionPassReward{
		PossessionType: reward.PossessionType,
		PossessionId:   reward.PossessionId,
		Count:          count,
	}
}

func toMissionReward(reward masterdata.EntityMMissionReward, count int32) *pb.MissionReward {
	return &pb.MissionReward{
		PossessionType: reward.PossessionType,
		PossessionId:   reward.PossessionId,
		Count:          count,
	}
}

func (s *MissionServiceServer) UpdateMissionProgress(ctx context.Context, req *pb.UpdateMissionProgressRequest) (*pb.UpdateMissionProgressResponse, error) {
	log.Printf("[MissionService] UpdateMissionProgress: cage=%v pictureBook=%v", req.CageMeasurableValues, req.PictureBookMeasurableValues)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	if err := recordCageValues(s.users, userId, req.CageMeasurableValues); err != nil {
		return nil, err
	}
	if err := recordPictureBookValues(s.users, userId, req.PictureBookMeasurableValues); err != nil {
		return nil, err
	}

	return &pb.UpdateMissionProgressResponse{}, nil
}
