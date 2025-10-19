package repository

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
)

type Conversation interface {
	CreateConversation(ctx context.Context, convo domain.Conversation) (domain.Conversation, error)
	GetConversationByID(ctx context.Context, id string) (domain.Conversation, error)
	GetUserConversations(ctx context.Context, userID string) ([]domain.Conversation, error)
	GetPrivateConversationByUsers(ctx context.Context, user1ID, user2ID string) (domain.Conversation, error)
	GetUnreadInfoForUser(ctx context.Context, userID string) ([]domain.ConversationUnreadInfo, error)
	DeleteConversation(ctx context.Context, id string) error
}
