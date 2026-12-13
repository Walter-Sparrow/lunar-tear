package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/friend"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const recommendedUsersMax = 100

var friendRejectionCodes = map[friend.Reason]model.NetworkMessageCode{
	friend.SelfTarget:           model.NetworkMessageCodeFriendNotFound,
	friend.TargetNotFound:       model.NetworkMessageCodeFriendNotFound,
	friend.AlreadyFriends:       model.NetworkMessageCodeAlreadyFriends,
	friend.OwnFriendListFull:    model.NetworkMessageCodeFriendLimitReached,
	friend.TargetFriendListFull: model.NetworkMessageCodeFriendLimitReached,
	friend.AlreadyRequested:     model.NetworkMessageCodeFriendRequestAlreadySent,
	friend.TargetRequestsFull:   model.NetworkMessageCodeFriendRequestBoxFull,
	friend.RequestNotFound:      model.NetworkMessageCodeFriendRequestNotFound,
	friend.NotFriends:           model.NetworkMessageCodeFriendNotFound,
	friend.AlreadyCheeredToday:  model.NetworkMessageCodeCheerAlreadySent,
	friend.SendLimitReached:     model.NetworkMessageCodeCheerAlreadySent,
	friend.NothingToCollect:     model.NetworkMessageCodeCheerAlreadyReceived,
	friend.ReceiveLimitReached:  model.NetworkMessageCodeCheerAlreadyReceived,
}

type FriendServiceServer struct {
	pb.UnimplementedFriendServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
	friends  store.FriendRepository
}

func NewFriendServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder, friends store.FriendRepository) *FriendServiceServer {
	return &FriendServiceServer{users: users, sessions: sessions, holder: holder, friends: friends}
}

func (s *FriendServiceServer) limits() friend.Limits {
	cfg := s.holder.Get().GameConfig

	return friend.Limits{
		MaxFriends:         int(cfg.UserFriendMaxNumber),
		MaxPendingRequests: int(cfg.UserFriendReceiveRequestMaxNumber),
		MaxSendCheers:      int(cfg.UserFriendSendCheerMaxNumber),
		MaxReceiveCheers:   int(cfg.UserFriendReceiveCheerMaxNumber),
	}
}

func (s *FriendServiceServer) rejection(ctx context.Context, reason friend.Reason) error {
	return APBError(ctx, model.ScreenTransitionTypeStay, friendRejectionCodes[reason])
}

func (s *FriendServiceServer) userIdByPlayerId(playerId int64) (int64, error) {
	userId, err := s.users.GetUserByPlayerId(playerId)
	if errors.Is(err, store.ErrNotFound) {
		return 0, nil
	}
	return userId, err
}

func (s *FriendServiceServer) playerIds(userIds []int64) ([]int64, error) {
	byUserId, err := s.users.GetPlayerIds(userIds)
	if err != nil {
		return nil, err
	}

	playerIds := make([]int64, 0, len(userIds))
	for _, userId := range userIds {
		playerIds = append(playerIds, byUserId[userId])
	}

	return playerIds, nil
}

func (s *FriendServiceServer) grantCheerStamina(userId int64, cheers int) error {
	if cheers == 0 {
		return nil
	}

	cat := s.holder.Get()
	nowMillis := gametime.NowMillis()
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		store.RecoverStamina(user, int32(cheers)*friend.StaminaMilliPerCheer, cat.Shop.MaxStaminaMillis[user.Status.Level], nowMillis)
	})

	return err
}

func (s *FriendServiceServer) recordCheersSent(userId int64, cheers int) error {
	if cheers == 0 {
		return nil
	}

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		store.AddPlayHistory(user, model.PlayHistoryTypeCheersSent, int64(cheers), gametime.NowMillis())
	})

	return err
}

func toUser(card store.UserCard) *pb.User {
	return &pb.User{
		PlayerId:          card.PlayerId,
		UserName:          card.Name,
		LastLoginDatetime: timestamppb.New(time.UnixMilli(card.LastLoginDatetime)),
		MaxDeckPower:      card.MaxDeckPower,
		FavoriteCostumeId: card.FavoriteCostumeId,
		Level:             card.Level,
	}
}

func (s *FriendServiceServer) toUsers(userIds []int64) ([]*pb.User, error) {
	cards, err := s.users.LoadUserCards(userIds)
	if err != nil {
		return nil, err
	}

	users := []*pb.User{}
	for _, userId := range userIds {
		if card, ok := cards[userId]; ok {
			users = append(users, toUser(card))
		}
	}

	return users, nil
}

func (s *FriendServiceServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	log.Printf("[FriendService] GetUser: playerId=%d", req.PlayerId)

	userId, err := s.userIdByPlayerId(req.PlayerId)
	if err != nil {
		return nil, fmt.Errorf("resolve player id: %w", err)
	}

	users, err := s.toUsers([]int64{userId})
	if err != nil {
		return nil, fmt.Errorf("load user card: %w", err)
	}

	if len(users) == 0 {
		return &pb.GetUserResponse{}, nil
	}

	return &pb.GetUserResponse{User: users[0]}, nil
}

func (s *FriendServiceServer) GetFriendList(ctx context.Context, req *pb.GetFriendListRequest) (*pb.GetFriendListResponse, error) {
	log.Printf("[FriendService] GetFriendList")

	userId := CurrentUserId(ctx, s.users, s.sessions)
	if err := recordWalkedDistance(s.users, userId, req.CageMeasurableValues); err != nil {
		return nil, err
	}

	list, err := s.friends.FriendList(userId, gametime.StartOfDayMillis())
	if err != nil {
		return nil, fmt.Errorf("load friend list: %w", err)
	}

	friendUserIds := make([]int64, len(list.Friends))
	for i, entry := range list.Friends {
		friendUserIds[i] = entry.UserId
	}

	cards, err := s.users.LoadUserCards(friendUserIds)
	if err != nil {
		return nil, fmt.Errorf("load friend cards: %w", err)
	}

	friendUsers := []*pb.FriendUser{}
	for _, entry := range list.Friends {
		card, ok := cards[entry.UserId]
		if !ok {
			continue
		}
		friendUsers = append(friendUsers, &pb.FriendUser{
			PlayerId:          card.PlayerId,
			UserName:          card.Name,
			LastLoginDatetime: timestamppb.New(time.UnixMilli(card.LastLoginDatetime)),
			MaxDeckPower:      card.MaxDeckPower,
			FavoriteCostumeId: card.FavoriteCostumeId,
			Level:             card.Level,
			CheerReceived:     entry.CheerReceived,
			CheerSent:         entry.CheerSent,
			StaminaReceived:   entry.StaminaReceived,
		})
	}

	return &pb.GetFriendListResponse{
		FriendUser:         friendUsers,
		SendCheerCount:     int32(list.SentCheerCount),
		ReceivedCheerCount: int32(list.ReceivedCheerCount),
	}, nil
}

func (s *FriendServiceServer) GetFriendRequestList(ctx context.Context, req *emptypb.Empty) (*pb.GetFriendRequestListResponse, error) {
	log.Printf("[FriendService] GetFriendRequestList")

	userId := CurrentUserId(ctx, s.users, s.sessions)
	requesterUserIds, err := s.friends.IncomingRequestUserIds(userId, gametime.NowMillis())
	if err != nil {
		return nil, fmt.Errorf("load friend requests: %w", err)
	}

	users, err := s.toUsers(requesterUserIds)
	if err != nil {
		return nil, fmt.Errorf("load requester cards: %w", err)
	}

	return &pb.GetFriendRequestListResponse{User: users}, nil
}

func (s *FriendServiceServer) SearchRecommendedUsers(ctx context.Context, req *emptypb.Empty) (*pb.SearchRecommendedUsersResponse, error) {
	log.Printf("[FriendService] SearchRecommendedUsers")

	userId := CurrentUserId(ctx, s.users, s.sessions)
	candidateUserIds, err := s.friends.RecommendedUserIds(userId, gametime.NowMillis(), recommendedUsersMax)
	if err != nil {
		return nil, fmt.Errorf("load recommended users: %w", err)
	}

	users, err := s.toUsers(candidateUserIds)
	if err != nil {
		return nil, fmt.Errorf("load recommended cards: %w", err)
	}

	return &pb.SearchRecommendedUsersResponse{Users: users}, nil
}

func (s *FriendServiceServer) SendFriendRequest(ctx context.Context, req *pb.SendFriendRequestRequest) (*pb.SendFriendRequestResponse, error) {
	log.Printf("[FriendService] SendFriendRequest: playerId=%d", req.PlayerId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	targetUserId, err := s.userIdByPlayerId(req.PlayerId)
	if err != nil {
		return nil, fmt.Errorf("resolve player id: %w", err)
	}

	reason, err := s.friends.SendRequest(userId, targetUserId, gametime.NowMillis(), s.limits())
	if err != nil {
		return nil, fmt.Errorf("send friend request: %w", err)
	}
	if reason != friend.Allowed {
		return nil, s.rejection(ctx, reason)
	}

	return &pb.SendFriendRequestResponse{}, nil
}

func (s *FriendServiceServer) AcceptFriendRequest(ctx context.Context, req *pb.AcceptFriendRequestRequest) (*pb.AcceptFriendRequestResponse, error) {
	log.Printf("[FriendService] AcceptFriendRequest: playerId=%d", req.PlayerId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	requesterUserId, err := s.userIdByPlayerId(req.PlayerId)
	if err != nil {
		return nil, fmt.Errorf("resolve player id: %w", err)
	}

	reason, err := s.friends.AcceptRequest(userId, requesterUserId, gametime.NowMillis(), s.limits())
	if err != nil {
		return nil, fmt.Errorf("accept friend request: %w", err)
	}
	if reason != friend.Allowed {
		return nil, s.rejection(ctx, reason)
	}

	return &pb.AcceptFriendRequestResponse{}, nil
}

func (s *FriendServiceServer) DeclineFriendRequest(ctx context.Context, req *pb.DeclineFriendRequestRequest) (*pb.DeclineFriendRequestResponse, error) {
	log.Printf("[FriendService] DeclineFriendRequest: playerIds=%v", req.PlayerId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	requesterUserIds := make([]int64, 0, len(req.PlayerId))
	for _, playerId := range req.PlayerId {
		requesterUserId, err := s.userIdByPlayerId(playerId)
		if err != nil {
			return nil, fmt.Errorf("resolve player id: %w", err)
		}
		requesterUserIds = append(requesterUserIds, requesterUserId)
	}

	if err := s.friends.DeclineRequests(userId, requesterUserIds); err != nil {
		return nil, fmt.Errorf("decline friend requests: %w", err)
	}

	return &pb.DeclineFriendRequestResponse{}, nil
}

func (s *FriendServiceServer) DeleteFriend(ctx context.Context, req *pb.DeleteFriendRequest) (*pb.DeleteFriendResponse, error) {
	log.Printf("[FriendService] DeleteFriend: playerId=%d", req.PlayerId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	friendUserId, err := s.userIdByPlayerId(req.PlayerId)
	if err != nil {
		return nil, fmt.Errorf("resolve player id: %w", err)
	}

	if err := s.friends.DeleteFriend(userId, friendUserId); err != nil {
		return nil, fmt.Errorf("delete friend: %w", err)
	}

	return &pb.DeleteFriendResponse{}, nil
}

func (s *FriendServiceServer) CheerFriend(ctx context.Context, req *pb.CheerFriendRequest) (*pb.CheerFriendResponse, error) {
	log.Printf("[FriendService] CheerFriend: playerId=%d", req.PlayerId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	friendUserId, err := s.userIdByPlayerId(req.PlayerId)
	if err != nil {
		return nil, fmt.Errorf("resolve player id: %w", err)
	}

	reason, err := s.friends.SendCheer(userId, friendUserId, gametime.StartOfDayMillis(), gametime.NowMillis(), s.limits())
	if err != nil {
		return nil, fmt.Errorf("send cheer: %w", err)
	}
	if reason != friend.Allowed {
		return nil, s.rejection(ctx, reason)
	}

	if err := s.recordCheersSent(userId, 1); err != nil {
		return nil, fmt.Errorf("record cheers sent: %w", err)
	}

	if err := s.grantCheerStamina(userId, 1); err != nil {
		return nil, fmt.Errorf("grant cheer stamina: %w", err)
	}

	return &pb.CheerFriendResponse{}, nil
}

func (s *FriendServiceServer) BulkCheerFriend(ctx context.Context, req *emptypb.Empty) (*pb.BulkCheerFriendResponse, error) {
	log.Printf("[FriendService] BulkCheerFriend")

	userId := CurrentUserId(ctx, s.users, s.sessions)
	friendUserIds, err := s.friends.SendCheers(userId, gametime.StartOfDayMillis(), gametime.NowMillis(), s.limits())
	if err != nil {
		return nil, fmt.Errorf("send cheers: %w", err)
	}

	playerIds, err := s.playerIds(friendUserIds)
	if err != nil {
		return nil, fmt.Errorf("resolve player ids: %w", err)
	}

	if err := s.recordCheersSent(userId, len(friendUserIds)); err != nil {
		return nil, fmt.Errorf("record cheers sent: %w", err)
	}

	if err := s.grantCheerStamina(userId, len(friendUserIds)); err != nil {
		return nil, fmt.Errorf("grant cheer stamina: %w", err)
	}

	return &pb.BulkCheerFriendResponse{PlayerId: playerIds}, nil
}

func (s *FriendServiceServer) ReceiveCheer(ctx context.Context, req *pb.ReceiveCheerRequest) (*pb.ReceiveCheerResponse, error) {
	log.Printf("[FriendService] ReceiveCheer: playerId=%d", req.PlayerId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	friendUserId, err := s.userIdByPlayerId(req.PlayerId)
	if err != nil {
		return nil, fmt.Errorf("resolve player id: %w", err)
	}

	reason, err := s.friends.CollectCheer(userId, friendUserId, gametime.StartOfDayMillis(), gametime.NowMillis(), s.limits())
	if err != nil {
		return nil, fmt.Errorf("collect cheer: %w", err)
	}
	if reason != friend.Allowed {
		return nil, s.rejection(ctx, reason)
	}

	if err := s.grantCheerStamina(userId, 1); err != nil {
		return nil, fmt.Errorf("grant cheer stamina: %w", err)
	}

	return &pb.ReceiveCheerResponse{}, nil
}

func (s *FriendServiceServer) BulkReceiveCheer(ctx context.Context, req *emptypb.Empty) (*pb.BulkReceiveCheerResponse, error) {
	log.Printf("[FriendService] BulkReceiveCheer")

	userId := CurrentUserId(ctx, s.users, s.sessions)
	friendUserIds, err := s.friends.CollectCheers(userId, gametime.StartOfDayMillis(), gametime.NowMillis(), s.limits())
	if err != nil {
		return nil, fmt.Errorf("collect cheers: %w", err)
	}

	playerIds, err := s.playerIds(friendUserIds)
	if err != nil {
		return nil, fmt.Errorf("resolve player ids: %w", err)
	}

	if err := s.grantCheerStamina(userId, len(friendUserIds)); err != nil {
		return nil, fmt.Errorf("grant cheer stamina: %w", err)
	}

	return &pb.BulkReceiveCheerResponse{PlayerId: playerIds}, nil
}
