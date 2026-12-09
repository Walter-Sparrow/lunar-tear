package service

import (
	"context"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/store"
)

type MissionServiceServer struct {
	pb.UnimplementedMissionServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
}

func NewMissionServiceServer(users store.UserRepository, sessions store.SessionRepository) *MissionServiceServer {
	return &MissionServiceServer{users: users, sessions: sessions}
}

func (s *MissionServiceServer) UpdateMissionProgress(ctx context.Context, req *pb.UpdateMissionProgressRequest) (*pb.UpdateMissionProgressResponse, error) {
	log.Printf("[MissionService] UpdateMissionProgress: cage=%v pictureBook=%v", req.CageMeasurableValues, req.PictureBookMeasurableValues)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	if err := recordWalkedDistance(s.users, userId, req.CageMeasurableValues); err != nil {
		return nil, err
	}

	return &pb.UpdateMissionProgressResponse{}, nil
}
