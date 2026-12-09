package interceptor

import (
	"context"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/service"
	"lunar-tear/server/internal/store"

	"google.golang.org/grpc"
)

var sessionExemptMethods = map[string]bool{
	pb.ConfigService_GetReviewServerConfig_FullMethodName:    true,
	pb.UserService_RegisterUser_FullMethodName:               true,
	pb.UserService_Auth_FullMethodName:                       true,
	pb.UserService_GetAndroidArgs_FullMethodName:             true,
	pb.UserService_TransferUser_FullMethodName:               true,
	pb.UserService_TransferUserByFacebook_FullMethodName:     true,
	pb.UserService_TransferUserByApple_FullMethodName:        true,
	pb.UserService_CheckTransferSetting_FullMethodName:       true,
	pb.DataService_GetLatestMasterDataVersion_FullMethodName: true,
	pb.DataService_GetUserDataNameV2_FullMethodName:          true,
}

func NewSessionInterceptor(sessions store.SessionRepository) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if sessionExemptMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		if _, err := service.SessionUserId(ctx, sessions); err != nil {
			log.Printf("[Session] rejected %s: %v", info.FullMethod, err)

			return nil, service.APBError(ctx, model.ScreenTransitionTypeStayAndUserAuth, model.NetworkMessageCodeProcessFailed)
		}

		return handler(ctx, req)
	}
}
