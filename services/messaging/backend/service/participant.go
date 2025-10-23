package service

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	customErrors "messaging-app/services/shared/helpers/errors"
)

type ParticipantService struct {
	participants  repository.Participant
	conversations repository.Conversation
	readState     repository.ReadState
}

func NewParticipantService(p repository.Participant, c repository.Conversation, r repository.ReadState) *ParticipantService {
	return &ParticipantService{participants: p, conversations: c, readState: r}
}

func (s *ParticipantService) AddUserToConversation(ctx context.Context, conversationID, userID string) error {
	// Ensure conversation exists
	_, err := s.conversations.GetConversationByID(ctx, conversationID)
	if err != nil {
		return customErrors.ErrResourceNotFound
	}

	err = s.readState.UpsertReadState(ctx, conversationID, userID)
	if err != nil {
		return err
	}

	participant := domain.Participant{
		ConversationID: conversationID,
		UserID:         userID,
	}

	return s.participants.AddParticipant(ctx, participant)
}

func (s *ParticipantService) RemoveUserFromConversation(ctx context.Context, conversationID, userID string) error {
	return s.participants.RemoveParticipant(ctx, conversationID, userID)
}

func (s *ParticipantService) GetParticipants(ctx context.Context, conversationID string) ([]domain.Participant, error) {
	return s.participants.GetParticipants(ctx, conversationID)
}
