package repository

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
)

type Message interface {
	CreateMessage(ctx context.Context, msg domain.Message) (domain.Message, error)
	GetMessagesByConversation(ctx context.Context, conversationID string) ([]domain.Message, error)
	GetNewMessagesAfterID(ctx context.Context, conversationID, lastMessageID string) ([]domain.Message, error)
	DeleteMessage(ctx context.Context, id string) error
}
