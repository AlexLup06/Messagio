package service

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	customErrors "messaging-app/services/shared/helpers/errors"

	"github.com/google/uuid"
)

type ParticipantService struct {
	participants  repository.Participant
	conversations repository.Conversation
}

func NewParticipantService(p repository.Participant, c repository.Conversation) *ParticipantService {
	return &ParticipantService{participants: p, conversations: c}
}

func (s *ParticipantService) AddUserToConversation(ctx context.Context, conversationID, userID uuid.UUID) error {
	// Ensure conversation exists
	_, err := s.conversations.GetConversationByID(ctx, conversationID)
	if err != nil {
		return customErrors.ErrResourceNotFound
	}

	participant := domain.Participant{
		ConversationID: conversationID,
		UserID:         userID,
	}

	return s.participants.AddParticipant(ctx, participant)
}

func (s *ParticipantService) RemoveUserFromConversation(ctx context.Context, conversationID, userID uuid.UUID) error {
	return s.participants.RemoveParticipant(ctx, conversationID, userID)
}

func (s *ParticipantService) GetParticipants(ctx context.Context, conversationID uuid.UUID) ([]domain.Participant, error) {
	return s.participants.GetParticipants(ctx, conversationID)
}
