package interceptor

import (
	"context"
	"log"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Recovery(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[gRPC] panic in %s: %v\n%s", info.FullMethod, r, debug.Stack())
			resp = nil
			err = status.Error(codes.Internal, "internal error")
		}
	}()

	return handler(ctx, req)
}
