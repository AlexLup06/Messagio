package grpc

import (
	"context"
	"time"

	messagingpb "messaging-app/services/shared/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewMessagingClient() (messagingpb.MessagingServiceClient, *grpc.ClientConn, error) {
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(
		"messaging:9090",
		grpc.WithTransportCredentials(insecure.NewCredentials()), // replaces WithInsecure()
	)
	if err != nil {
		return nil, nil, err
	}

	client := messagingpb.NewMessagingServiceClient(conn)
	return client, conn, nil
}

func NewAuthClient() (messagingpb.AuthServiceClient, *grpc.ClientConn, error) {
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(
		"auth:9090",
		grpc.WithTransportCredentials(insecure.NewCredentials()), // replaces WithInsecure()
	)
	if err != nil {
		return nil, nil, err
	}

	client := messagingpb.NewAuthServiceClient(conn)
	return client, conn, nil
}
