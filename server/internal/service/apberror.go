package service

import (
	"context"
	"strconv"

	"lunar-tear/server/internal/model"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func APBError(ctx context.Context, transition model.ScreenTransitionType, code model.NetworkMessageCode) error {
	messageCode := strconv.Itoa(int(code))
	grpc.SetTrailer(ctx, metadata.Pairs(
		"x-apb-screen-transition-type", strconv.Itoa(int(transition)),
		"x-apb-message-code", messageCode,
		"x-apb-message-text-id", messageCode,
	))

	return status.Errorf(codes.FailedPrecondition, "client message %s", messageCode)
}
