package repository

import (
	"context"

	"messaging-app/services/messaging/backend/domain"

	"github.com/google/uuid"
)

type Conversation interface {
	CreateConversation(ctx context.Context, convo domain.Conversation) (domain.Conversation, error)
	GetConversationByID(ctx context.Context, id uuid.UUID) (domain.Conversation, error)
	GetUserConversations(ctx context.Context, userID uuid.UUID) ([]domain.Conversation, error)
	DeleteConversation(ctx context.Context, id uuid.UUID) error
}
