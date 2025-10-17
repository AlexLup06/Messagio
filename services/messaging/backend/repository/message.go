package repository

import (
	"context"

	"messaging-app/services/messaging/backend/domain"

	"github.com/google/uuid"
)

type Message interface {
	CreateMessage(ctx context.Context, msg domain.Message) (domain.Message, error)
	GetMessagesByConversation(ctx context.Context, conversationID uuid.UUID) ([]domain.Message, error)
	MarkDelivered(ctx context.Context, messageID uuid.UUID) error
	DeleteMessage(ctx context.Context, id uuid.UUID) error
}
