package grpc

import (
	"context"
	"log"
	"net"

	"messaging-app/services/shared/dto"
	messagingpb "messaging-app/services/shared/proto"

	"messaging-app/services/messaging/backend/service"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type GRPCMessagingServer struct {
	messagingpb.UnimplementedMessagingServiceServer
	messageService      *service.MessageService
	conversationService *service.ConversationService
}

// constructor
func NewGRPCMessagingServer(
	messageService *service.MessageService,
	conversationService *service.ConversationService,
) *GRPCMessagingServer {
	return &GRPCMessagingServer{
		messageService:      messageService,
		conversationService: conversationService,
	}
}

// --- gRPC Methods ---

func (s *GRPCMessagingServer) GetMessages(ctx context.Context, req *messagingpb.GetMessagesRequest) (*messagingpb.GetMessagesResponse, error) {
	convoID := req.GetConversationId()
	messages, err := s.messageService.GetMessages(ctx, uuidFromString(convoID))
	if err != nil {
		return nil, err
	}

	resp := &messagingpb.GetMessagesResponse{}
	for _, m := range messages {
		resp.Messages = append(resp.Messages, &messagingpb.Message{
			Id:             m.ID.String(),
			SenderId:       m.SenderID.String(),
			ConversationId: m.ConversationID.String(),
			Content:        m.Body,
			CreatedAt:      m.CreatedAt.String(),
		})
	}
	return resp, nil
}

func (s *GRPCMessagingServer) SendMessage(ctx context.Context, req *messagingpb.SendMessageRequest) (*messagingpb.SendMessageResponse, error) {
	dto := dto.SendMessageDTO{
		ConversationID: uuidFromString(req.GetConversationId()),
		SenderID:       uuidFromString(req.GetSenderId()),
		Body:           req.GetContent(),
	}

	msg, err := s.messageService.SendMessage(ctx, dto)
	if err != nil {
		return nil, err
	}

	return &messagingpb.SendMessageResponse{
		Message: &messagingpb.Message{
			Id:             msg.ID.String(),
			SenderId:       msg.SenderID.String(),
			ConversationId: msg.ConversationID.String(),
			Content:        msg.Body,
			CreatedAt:      msg.CreatedAt.String(),
		},
	}, nil
}

func (s *GRPCMessagingServer) GetUserConversations(ctx context.Context, req *messagingpb.GetUserConversationsRequest) (*messagingpb.GetUserConversationsResponse, error) {
	userID := uuidFromString(req.GetUserId())
	convos, err := s.conversationService.GetUserConversations(ctx, userID)
	if err != nil {
		return nil, err
	}

	resp := &messagingpb.GetUserConversationsResponse{}
	for _, c := range convos {
		name := ""
		if c.Name != nil {
			name = *c.Name
		}

		participantIds := []string{}
		for _, participant := range c.Participants {
			participantIds = append(participantIds, participant.ID)
		}

		resp.Conversations = append(resp.Conversations, &messagingpb.Conversation{
			Id:             c.ID.String(),
			Name:           name,
			ParticipantIds: participantIds,
		})
	}
	return resp, nil
}

// helper functions
func uuidFromString(id string) uuid.UUID {
	u, _ := uuid.Parse(id)
	return u
}

func toStringSlice(uuids []uuid.UUID) []string {
	s := make([]string, len(uuids))
	for i, u := range uuids {
		s[i] = u.String()
	}
	return s
}

// run server
func RunGRPCServer(messageService *service.MessageService, conversationService *service.ConversationService) error {
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer()
	messagingpb.RegisterMessagingServiceServer(grpcServer, NewGRPCMessagingServer(messageService, conversationService))

	log.Println("🚀 gRPC server running on :9090")
	return grpcServer.Serve(lis)
}
