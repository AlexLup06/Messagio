package db

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	customErrors "messaging-app/services/shared/helpers/errors"

	"github.com/google/uuid"
)

type messageDb struct{}

func NewMessageDb() repository.Message {
	return &messageDb{}
}

func (m *messageDb) CreateMessage(ctx context.Context, msg domain.Message) (domain.Message, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.Message{}, err
	}

	err = db.Create(&msg).Error
	if err != nil {
		return domain.Message{}, err
	}

	return msg, nil
}

func (m *messageDb) GetMessagesByConversation(ctx context.Context, conversationID uuid.UUID) ([]domain.Message, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return nil, err
	}

	var messages []domain.Message
	err = db.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages).Error
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (m *messageDb) MarkDelivered(ctx context.Context, messageID uuid.UUID) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	result := db.Model(&domain.Message{}).
		Where("id = ?", messageID).
		Update("delivered", true)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return customErrors.ErrResourceNotFound
	}

	return nil
}

func (m *messageDb) DeleteMessage(ctx context.Context, id uuid.UUID) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	err = db.Delete(&domain.Message{}, "id = ?", id).Error
	if err != nil {
		return err
	}

	return nil
}
