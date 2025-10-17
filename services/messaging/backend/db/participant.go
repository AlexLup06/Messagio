package db

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	customErrors "messaging-app/services/shared/helpers/errors"

	"github.com/google/uuid"
)

type participantDb struct{}

func NewParticipantDb() repository.Participant {
	return &participantDb{}
}

func (p *participantDb) AddParticipant(ctx context.Context, participant domain.Participant) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	// Check if already exists
	var existing domain.Participant
	err = db.Model(&domain.Participant{}).
		Where("conversation_id = ? AND user_id = ?", participant.ConversationID, participant.UserID).
		First(&existing).Error

	if err == nil {
		return customErrors.ErrAlreadyExists
	}

	err = db.Create(&participant).Error
	if err != nil {
		return err
	}

	return nil
}

func (p *participantDb) GetParticipants(ctx context.Context, conversationID uuid.UUID) ([]domain.Participant, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return nil, err
	}

	var participants []domain.Participant
	err = db.Where("conversation_id = ?", conversationID).Find(&participants).Error
	if err != nil {
		return nil, err
	}

	return participants, nil
}

func (p *participantDb) RemoveParticipant(ctx context.Context, conversationID, userID uuid.UUID) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	err = db.Delete(&domain.Participant{}, "conversation_id = ? AND user_id = ?", conversationID, userID).Error
	if err != nil {
		return err
	}

	return nil
}
