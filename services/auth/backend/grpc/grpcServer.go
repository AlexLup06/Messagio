package grpc

import (
	"context"
	"log"
	"messaging-app/services/auth/backend/repository"
	"messaging-app/services/auth/backend/service"
	messagingpb "messaging-app/services/shared/proto"
	"net"

	"google.golang.org/grpc"
)

type GRPCAuthServer struct {
	messagingpb.UnimplementedAuthServiceServer
	userService *service.UserService
}

// constructor
func NewGRPCAuthServer(userService *service.UserService) *GRPCAuthServer {
	return &GRPCAuthServer{userService: userService}
}

func (s *GRPCAuthServer) GetUserId(ctx context.Context, req *messagingpb.GetUserIdRequest) (*messagingpb.GetUserIdResponse, error) {
	convoID := req.GetUsername()
	user, err := s.userService.GetUserByUsername(ctx, convoID)
	if err != nil {
		return nil, err
	}

	resp := &messagingpb.GetUserIdResponse{UserId: user.ID}

	return resp, nil
}

func (s *GRPCAuthServer) GetUsernames(ctx context.Context, req *messagingpb.GetUsernameRequest) (*messagingpb.GetUsernameResponse, error) {
	userIds := req.GetUserIds()
	users, err := s.userService.GetUsersByIds(ctx, userIds)
	if err != nil {
		return nil, err
	}

	usernameAndIds := []*messagingpb.UsernamesAndIds{}

	for _, user := range users {
		usernameAndIds = append(usernameAndIds, &messagingpb.UsernamesAndIds{UserId: user.ID, Username: user.Username})
	}

	resp := &messagingpb.GetUsernameResponse{UsernamesAndIds: usernameAndIds}

	return resp, nil
}

// run server
func RunGRPCServer(
	userService *service.UserService,
	contextDb repository.ContextDb,

) error {
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		return err
	}

	serverOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(DbInterceptor(contextDb)),
	}

	grpcServer := grpc.NewServer(serverOpts...)
	messagingpb.RegisterAuthServiceServer(grpcServer, NewGRPCAuthServer(userService))

	log.Println("🚀 gRPC server running on :9090")
	return grpcServer.Serve(lis)
}
