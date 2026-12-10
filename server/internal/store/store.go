package store

import (
	"errors"
	"time"

	"lunar-tear/server/internal/model"
)

var (
	ErrNotFound       = errors.New("store: not found")
	ErrAlreadyClaimed = errors.New("store: already claimed")
)

type Clock func() time.Time

type UserRepository interface {
	CreateUser(uuid string, platform model.ClientPlatform) (int64, error)
	GetUserByUUID(uuid string) (int64, error)
	GetUserByPlayerId(playerId int64) (int64, error)
	GetPlayerIds(userIds []int64) (map[int64]int64, error)
	LoadUser(userId int64) (UserState, error)
	LoadUserCards(userIds []int64) (map[int64]UserCard, error)
	UpdateUser(userId int64, mutate func(*UserState)) (UserState, error)
	SetFacebookId(userId int64, facebookId int64) error
	GetUserByFacebookId(facebookId int64) (int64, error)
	GetFacebookId(userId int64) (int64, error)
	ClearFacebookId(userId int64) error
	UpdateUUID(userId int64, newUuid string) error
}

type UserCard struct {
	PlayerId          int64
	Name              string
	LastLoginDatetime int64
	MaxDeckPower      int32
	FavoriteCostumeId int32
	Level             int32
}

type SessionRepository interface {
	CreateSession(uuid string, ttl time.Duration) (SessionState, error)
	ResolveUserId(sessionKey string) (int64, error)
	DeleteOtherSessions(userId int64, keepUuid string) error
}
