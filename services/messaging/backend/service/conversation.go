package service

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	"messaging-app/services/shared/dto"
	customErrors "messaging-app/services/shared/helpers/errors"
)

type ConversationService struct {
	conversations repository.Conversation
	participants  repository.Participant
	readState     repository.ReadState
}

func NewConversationService(
	c repository.Conversation,
	p repository.Participant,
	r repository.ReadState,
) *ConversationService {
	return &ConversationService{conversations: c, participants: p, readState: r}
}

func (s *ConversationService) CreateConversation(ctx context.Context, dto dto.CreateConversationDTO) (domain.Conversation, error) {
	// ✅ check for existing 1:1 conversation
	if len(dto.UserIDs) == 2 && dto.Name == "" {
		_, err := s.conversations.GetPrivateConversationByUsers(ctx, dto.UserIDs[0], dto.UserIDs[1])
		if err == nil {
			// ✅ found one, return it
			return domain.Conversation{}, customErrors.ErrAlreadyExists
		}
	}

	convo := domain.Conversation{
		Name:    &dto.Name,
		IsGroup: dto.Name != "",
	}

	convo, err := s.conversations.CreateConversation(ctx, convo)
	if err != nil {
		return convo, err
	}
	for _, userId := range dto.UserIDs {
		err = s.readState.UpsertReadState(ctx, convo.ID, userId)
		if err != nil {
			return domain.Conversation{}, customErrors.ErrAlreadyExists
		}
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

func (s *ConversationService) GetUserConversations(ctx context.Context, userID string) ([]domain.Conversation, error) {
	return s.conversations.GetUserConversations(ctx, userID)
}

func (s *ConversationService) GetUnreadInfoForUser(ctx context.Context, userID string) ([]domain.ConversationUnreadInfo, error) {
	return s.conversations.GetUnreadInfoForUser(ctx, userID)
}

func (s *ConversationService) GetConversationByID(ctx context.Context, id string) (domain.Conversation, error) {
	return s.conversations.GetConversationByID(ctx, id)
}
