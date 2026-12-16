package service

import (
	"context"
	"log"

	pb "lunar-tear/server/gen/proto"

	"google.golang.org/protobuf/types/known/emptypb"
)

type IndividualpopServiceServer struct {
	pb.UnimplementedIndividualpopServiceServer
}

func NewIndividualpopServiceServer() *IndividualpopServiceServer {
	return &IndividualpopServiceServer{}
}

func (s *IndividualpopServiceServer) GetUnreadPop(ctx context.Context, req *emptypb.Empty) (*pb.GetUnreadPopResponse, error) {
	log.Printf("[IndividualpopService] GetUnreadPop")

	return &pb.GetUnreadPopResponse{UnreadPop: []string{}}, nil
}
