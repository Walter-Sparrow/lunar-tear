package service

import (
	"context"
	"errors"
	"fmt"

	"lunar-tear/server/internal/store"

	"google.golang.org/grpc/metadata"
)

var errNoSessionKey = errors.New("no session key")

func SessionUserId(ctx context.Context, sessions store.SessionRepository) (int64, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	keys := md.Get("x-apb-session-key")
	if len(keys) == 0 || keys[0] == "" {
		return 0, errNoSessionKey
	}

	userId, err := sessions.ResolveUserId(keys[0])
	if err != nil {
		return 0, fmt.Errorf("resolve session key %q: %w", keys[0], err)
	}

	return userId, nil
}

func CurrentUserId(ctx context.Context, _ store.UserRepository, sessions store.SessionRepository) int64 {
	userId, _ := SessionUserId(ctx, sessions)

	return userId
}
