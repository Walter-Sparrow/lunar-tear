package service

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type PortalCageServiceServer struct {
	pb.UnimplementedPortalCageServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewPortalCageServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *PortalCageServiceServer {
	return &PortalCageServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *PortalCageServiceServer) UpdatePortalCageSceneProgress(ctx context.Context, req *pb.UpdatePortalCageSceneProgressRequest) (*pb.UpdatePortalCageSceneProgressResponse, error) {
	log.Printf("[PortalCageService] UpdatePortalCageSceneProgress: portalCageSceneId=%d", req.PortalCageSceneId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		now := gametime.NowMillis()
		user.PortalCageStatus.IsCurrentProgress = true
		user.PortalCageStatus.LatestVersion = now
		// Mama's Room ends any active replay — flip flow type to MainFlow;
		// ReplayFlow* stay sticky (matches original userdata snapshot).
		if user.MainQuest.CurrentQuestFlowType != int32(model.QuestFlowTypeMainFlow) {
			user.MainQuest.CurrentQuestFlowType = int32(model.QuestFlowTypeMainFlow)
			user.MainQuest.LatestVersion = now
		}
		// Returning to Mama's Room also ends any active side story.
		if user.SideStoryActiveProgress.CurrentSideStoryQuestId != 0 {
			user.SideStoryActiveProgress = store.SideStoryActiveProgress{
				LatestVersion: now,
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("portal cage update portal cage scene progress: %w", err)
	}
	return &pb.UpdatePortalCageSceneProgressResponse{}, nil
}

func (s *PortalCageServiceServer) GetDropItem(ctx context.Context, _ *emptypb.Empty) (*pb.GetDropItemResponse, error) {
	log.Printf("[PortalCageService] GetDropItem")

	cat := s.holder.Get()
	userId := CurrentUserId(ctx, s.users, s.sessions)

	var items []*pb.PortalCageDropItem
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		now := gametime.NowMillis()
		stock := cat.PortalCageFruit.Stock(*user, now)
		if stock == 0 {
			return
		}

		for _, drop := range cat.PortalCageFruit.Pick(stock, rand.Intn) {
			cat.QuestHandler.Granter.GrantFull(user, drop.PossessionType, drop.PossessionId, drop.Count, now)
			items = append(items, &pb.PortalCageDropItem{
				PossessionType: int32(drop.PossessionType),
				PossessionId:   drop.PossessionId,
				Count:          drop.Count,
			})
		}

		user.PortalCageStatus.DropItemStartDatetime = now
		user.PortalCageStatus.CurrentDropItemCount = 0
		user.PortalCageStatus.LatestVersion = now
	})
	if err != nil {
		return nil, fmt.Errorf("portal cage get drop item: %w", err)
	}

	return &pb.GetDropItemResponse{PortalCageDropItem: items}, nil
}
