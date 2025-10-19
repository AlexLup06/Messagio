package repository

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
)

type Participant interface {
	AddParticipant(ctx context.Context, participant domain.Participant) error
	GetParticipants(ctx context.Context, conversationID string) ([]domain.Participant, error)
	RemoveParticipant(ctx context.Context, conversationID, userID string) error
}
