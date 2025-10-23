package grpc

import (
	"context"
	"log"
	"net"
	"time"

	"messaging-app/services/shared/dto"
	messagingpb "messaging-app/services/shared/proto"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	"messaging-app/services/messaging/backend/service"

	"google.golang.org/grpc"
)

type GRPCMessagingServer struct {
	messagingpb.UnimplementedMessagingServiceServer
	messageService      *service.MessageService
	conversationService *service.ConversationService
	participantService  *service.ParticipantService
}

// constructor
func NewGRPCMessagingServer(
	messageService *service.MessageService,
	conversationService *service.ConversationService,
	participantService *service.ParticipantService,

) *GRPCMessagingServer {
	return &GRPCMessagingServer{
		messageService:      messageService,
		conversationService: conversationService,
		participantService:  participantService,
	}
}

// --- gRPC Methods ---

func (s *GRPCMessagingServer) SendMessage(ctx context.Context, req *messagingpb.SendMessageRequest) (*messagingpb.SendMessageResponse, error) {
	dto := dto.SendMessageDTO{
		ConversationID: req.GetConversationId(),
		SenderID:       req.GetSenderId(),
		Body:           req.GetContent(),
	}

	msg, err := s.messageService.SendMessage(ctx, dto)
	if err != nil {
		return nil, err
	}

	return &messagingpb.SendMessageResponse{
		Message: &messagingpb.Message{
			Id:             msg.ID,
			SenderId:       msg.SenderID,
			ConversationId: msg.ConversationID,
			Content:        msg.Body,
			CreatedAt:      msg.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *GRPCMessagingServer) GetUserConversations(ctx context.Context, req *messagingpb.GetUserConversationsRequest) (*messagingpb.GetUserConversationsResponse, error) {
	userId := req.GetUserId()
	convos, err := s.conversationService.GetUserConversations(ctx, userId)
	if err != nil {
		return nil, err
	}

	convoUnreadInfo, err := s.conversationService.GetUnreadInfoForUser(ctx, userId)
	if err != nil {
		return nil, err
	}

	unreadMap := make(map[string]domain.ConversationUnreadInfo)
	for _, u := range convoUnreadInfo {
		unreadMap[u.ConversationID] = u
	}

	resp := &messagingpb.GetUserConversationsResponse{}
	for _, c := range convos {
		name := ""
		if c.Name != nil {
			name = *c.Name
		}

		participantUserIds := []string{}
		for _, participant := range c.Participants {
			participantUserIds = append(participantUserIds, participant.UserID)
		}

		resp.Conversations = append(resp.Conversations, &messagingpb.Conversation{
			Id:                 c.ID,
			Name:               name,
			ParticipantUserIds: participantUserIds,
			HasUnreadMessages:  unreadMap[c.ID].HasNewMessages,
			IsGroup:            c.IsGroup,
		})
	}
	return resp, nil
}

func (s *GRPCMessagingServer) CreateConversation(
	ctx context.Context,
	req *messagingpb.CreateConversationRequest,
) (*messagingpb.CreateConversationResponse, error) {

	dto := dto.CreateConversationDTO{
		UserIDs: req.GetUserIds(),
		Name:    req.GetName(),
	}

	convo, err := s.conversationService.CreateConversation(ctx, dto)
	if err != nil {
		return nil, err
	}

	// map domain.Conversation → proto.Conversation
	name := ""
	if convo.Name != nil {
		name = *convo.Name
	}

	participantUserIds := []string{}
	for _, p := range convo.Participants {
		participantUserIds = append(participantUserIds, p.UserID)
	}

	return &messagingpb.CreateConversationResponse{
		Conversation: &messagingpb.Conversation{
			Id:                 convo.ID,
			Name:               name,
			ParticipantUserIds: participantUserIds,
			IsGroup:            convo.IsGroup,
		},
	}, nil
}

func (s *GRPCMessagingServer) GetActiveConversation(
	ctx context.Context,
	req *messagingpb.GetActiveConversationRequest,
) (*messagingpb.GetActiveConversationResponse, error) {

	convoID := req.GetConversationId()

	// 🧩 1. Get conversation + participants
	convo, err := s.conversationService.GetConversationByID(ctx, convoID)
	if err != nil {
		return nil, err
	}

	// 🧩 2. Get messages for the conversation
	messages, lastRead, err := s.messageService.GetMessages(ctx, convoID, req.GetUserId())
	if err != nil {
		return nil, err
	}

	// 🧩 3. Build response
	name := ""
	if convo.Name != nil {
		name = *convo.Name
	}

	participantUserIds := []string{}
	for _, p := range convo.Participants {
		participantUserIds = append(participantUserIds, p.UserID)
	}

	msgList := []*messagingpb.Message{}
	for _, m := range messages {
		msgList = append(msgList, &messagingpb.Message{
			Id:             m.ID,
			SenderId:       m.SenderID,
			ConversationId: m.ConversationID,
			Content:        m.Body,
			CreatedAt:      m.CreatedAt.Format(time.RFC3339),
		})
	}

	return &messagingpb.GetActiveConversationResponse{
		Conversation: &messagingpb.Conversation{
			Id:                 convo.ID,
			Name:               name,
			ParticipantUserIds: participantUserIds,
			IsGroup:            convo.IsGroup,
		},
		Messages: msgList,
		LastRead: lastRead.Format(time.RFC3339),
	}, nil
}

func (s *GRPCMessagingServer) GetNewMessages(ctx context.Context, req *messagingpb.GetNewMessagesRequest) (*messagingpb.GetNewMessagesResponse, error) {
	messages, err := s.messageService.GetNewMessagesAfterID(ctx, req.GetConversationId(), req.GetLastMessageId(), req.GetUserId())
	if err != nil {
		return nil, err
	}

	resp := &messagingpb.GetNewMessagesResponse{}
	for _, m := range messages {
		resp.Messages = append(resp.Messages, &messagingpb.Message{
			Id:             m.ID,
			SenderId:       m.SenderID,
			ConversationId: m.ConversationID,
			Content:        m.Body,
			CreatedAt:      m.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return resp, nil
}

func (s *GRPCMessagingServer) AddUserToGroup(
	ctx context.Context,
	req *messagingpb.AddUserToGroupRequest,
) (*messagingpb.AddUserToGroupResponse, error) {

	convoID := req.GetConversationId()
	userID := req.GetUserId()

	// 🧩 1. Add the user to the conversation via ParticipantService
	err := s.participantService.AddUserToConversation(ctx, convoID, userID)
	if err != nil {
		return nil, err
	}

	// 🧩 2. Retrieve updated conversation
	convo, err := s.conversationService.GetConversationByID(ctx, convoID)
	if err != nil {
		return nil, err
	}

	// 🧩 3. Map domain → proto
	name := ""
	if convo.Name != nil {
		name = *convo.Name
	}

	participantUserIds := []string{}
	for _, p := range convo.Participants {
		participantUserIds = append(participantUserIds, p.UserID)
	}

	return &messagingpb.AddUserToGroupResponse{
		Conversation: &messagingpb.Conversation{
			Id:                 convo.ID,
			Name:               name,
			ParticipantUserIds: participantUserIds,
			IsGroup:            convo.IsGroup,
		},
	}, nil
}

// run server
func RunGRPCServer(
	messageService *service.MessageService,
	conversationService *service.ConversationService,
	participantService *service.ParticipantService,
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
	messagingpb.RegisterMessagingServiceServer(grpcServer, NewGRPCMessagingServer(messageService, conversationService, participantService))

	log.Println("🚀 gRPC server running on :9090")
	return grpcServer.Serve(lis)
}
