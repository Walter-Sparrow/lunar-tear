package interceptor

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRecoveryTurnsPanicIntoInternalError(t *testing.T) {
	info := &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}
	panicking := func(context.Context, any) (any, error) { panic("boom") }

	resp, err := Recovery(context.Background(), nil, info, panicking)

	if resp != nil {
		t.Fatalf("resp = %v, want nil", resp)
	}
	if status.Code(err) != codes.Internal {
		t.Fatalf("code = %v, want Internal", status.Code(err))
	}
}

func TestRecoveryPassesThroughResult(t *testing.T) {
	info := &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}
	ok := func(context.Context, any) (any, error) { return "done", nil }

	resp, err := Recovery(context.Background(), nil, info, ok)

	if err != nil || resp != "done" {
		t.Fatalf("resp, err = %v, %v", resp, err)
	}
}
