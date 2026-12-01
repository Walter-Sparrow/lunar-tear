package service

import (
	"context"
	"fmt"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type NotificationServiceServer struct {
	pb.UnimplementedNotificationServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	friends  store.FriendRepository
}

func NewNotificationServiceServer(users store.UserRepository, sessions store.SessionRepository, friends store.FriendRepository) *NotificationServiceServer {
	return &NotificationServiceServer{users: users, sessions: sessions, friends: friends}
}

func (s *NotificationServiceServer) GetHeaderNotification(ctx context.Context, req *emptypb.Empty) (*pb.GetHeaderNotificationResponse, error) {
	log.Printf("[NotificationService] GetHeaderNotification")
	userId := CurrentUserId(ctx, s.users, s.sessions)

	friendRequestCount, err := s.friends.PendingRequestCount(userId, gametime.NowMillis())
	if err != nil {
		return nil, fmt.Errorf("count friend requests: %w", err)
	}

	user, err := s.users.LoadUser(userId)
	if err != nil {
		return &pb.GetHeaderNotificationResponse{
			GiftNotReceiveCount:       0,
			FriendRequestReceiveCount: int32(friendRequestCount),
			IsExistUnreadInformation:  false,
		}, nil
	}
	return &pb.GetHeaderNotificationResponse{
		GiftNotReceiveCount:       int32(len(user.Gifts.NotReceived)),
		FriendRequestReceiveCount: int32(friendRequestCount),
		IsExistUnreadInformation:  user.Notifications.IsExistUnreadInformation,
	}, nil
}
