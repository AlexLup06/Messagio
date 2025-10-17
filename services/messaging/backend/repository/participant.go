package repository

import (
	"context"

	"messaging-app/services/messaging/backend/domain"

	"github.com/google/uuid"
)

type Participant interface {
	AddParticipant(ctx context.Context, participant domain.Participant) error
	GetParticipants(ctx context.Context, conversationID uuid.UUID) ([]domain.Participant, error)
	RemoveParticipant(ctx context.Context, conversationID, userID uuid.UUID) error
}
