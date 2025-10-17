package service

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	"messaging-app/services/shared/dto"

	"github.com/google/uuid"
)

type ConversationService struct {
	conversations repository.Conversation
	participants  repository.Participant
}

func NewConversationService(c repository.Conversation, p repository.Participant) *ConversationService {
	return &ConversationService{conversations: c, participants: p}
}

func (s *ConversationService) CreateConversation(ctx context.Context, dto dto.CreateConversationDTO) (domain.Conversation, error) {
	convo := domain.Conversation{
		Name:    dto.Name,
		IsGroup: len(dto.UserIDs) > 2,
	}

	convo, err := s.conversations.CreateConversation(ctx, convo)
	if err != nil {
		return convo, err
	}

	for _, userID := range dto.UserIDs {
		part := domain.Participant{
			ConversationID: convo.ID,
			UserID:         userID,
		}
		if err := s.participants.AddParticipant(ctx, part); err != nil {
			return convo, err
		}
	}

	return convo, nil
}

func (s *ConversationService) GetUserConversations(ctx context.Context, userID uuid.UUID) ([]domain.Conversation, error) {
	return s.conversations.GetUserConversations(ctx, userID)
}

func (s *ConversationService) GetConversationByID(ctx context.Context, id uuid.UUID) (domain.Conversation, error) {
	return s.conversations.GetConversationByID(ctx, id)
}
