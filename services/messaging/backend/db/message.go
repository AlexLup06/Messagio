package db

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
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

func (m *messageDb) GetMessagesByConversation(ctx context.Context, conversationID string) ([]domain.Message, error) {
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

func (m *messageDb) DeleteMessage(ctx context.Context, id string) error {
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

func (m *messageDb) GetNewMessagesAfterID(ctx context.Context, conversationID, lastMessageID string) ([]domain.Message, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return nil, err
	}

	if lastMessageID == "undefined" {
		return m.GetMessagesByConversation(ctx, conversationID)
	}

	var lastMessage domain.Message
	if err := db.Where("id = ?", lastMessageID).First(&lastMessage).Error; err != nil {
		// if not found, return all
		return m.GetMessagesByConversation(ctx, conversationID)
	}

	var messages []domain.Message
	err = db.
		Where("conversation_id = ? AND created_at > ?", conversationID, lastMessage.CreatedAt).
		Order("created_at ASC").
		Find(&messages).Error

	return messages, err
}
