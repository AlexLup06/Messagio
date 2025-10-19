package repository

import (
	"context"
	"messaging-app/services/messaging/backend/domain"
)

type ReadState interface {
	UpsertReadState(ctx context.Context, conversationID, userID string) error
	GetReadState(ctx context.Context, conversationID, userID string) (domain.ReadState, error)
	DeleteReadState(ctx context.Context, conversationID, userID string) error
}
