package service

import (
	"context"
	"time"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	"messaging-app/services/shared/dto"
	customErrors "messaging-app/services/shared/helpers/errors"
)

type MessageService struct {
	messages      repository.Message
	participants  repository.Participant
	conversations repository.Conversation
	readState     repository.ReadState
}

func NewMessageService(
	m repository.Message,
	p repository.Participant,
	c repository.Conversation,
	r repository.ReadState,
) *MessageService {
	return &MessageService{
		messages:      m,
		participants:  p,
		conversations: c,
		readState:     r,
	}
}

func (s *MessageService) SendMessage(ctx context.Context, dto dto.SendMessageDTO) (domain.Message, error) {
	// Optional: check if user is a participant
	participants, err := s.participants.GetParticipants(ctx, dto.ConversationID)
	if err != nil {
		return domain.Message{}, err
	}
	found := false
	for _, p := range participants {
		if p.UserID == dto.SenderID {
			found = true
			break
		}
	}
	if !found {
		return domain.Message{}, customErrors.ErrForbidden
	}

	msg := domain.Message{
		ConversationID: dto.ConversationID,
		SenderID:       dto.SenderID,
		Body:           dto.Body,
	}

	return s.messages.CreateMessage(ctx, msg)
}

func (s *MessageService) GetMessages(ctx context.Context, conversationID, userId string) ([]domain.Message, time.Time, error) {
	readState, err := s.readState.GetReadState(ctx, conversationID, userId)
	if err != nil {
		return nil, time.Time{}, err
	}
	messages, err := s.messages.GetMessagesByConversation(ctx, conversationID)
	if err != nil {
		return nil, time.Time{}, err
	}
	s.readState.UpsertReadState(ctx, conversationID, userId)
	return messages, readState.LastReadAt, nil
}

func (s *MessageService) GetNewMessagesAfterID(ctx context.Context, conversationID, lastMessageID, userId string) ([]domain.Message, error) {
	s.readState.UpsertReadState(ctx, conversationID, userId)
	return s.messages.GetNewMessagesAfterID(ctx, conversationID, lastMessageID)
}
