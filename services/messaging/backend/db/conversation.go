package db

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"

	customErrors "messaging-app/services/shared/helpers/errors"

	"github.com/google/uuid"
)

type conversationDb struct{}

func NewConversationDb() repository.Conversation {
	return &conversationDb{}
}

func (c *conversationDb) CreateConversation(ctx context.Context, convo domain.Conversation) (domain.Conversation, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.Conversation{}, err
	}

	err = db.Model(&domain.Conversation{}).Create(&convo).Error
	if err != nil {
		return domain.Conversation{}, err
	}

	return convo, nil
}

func (c *conversationDb) GetConversationByID(ctx context.Context, id uuid.UUID) (domain.Conversation, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.Conversation{}, err
	}

	var convo domain.Conversation
	err = db.Preload("Participants").Preload("Messages").
		Where("id = ?", id).First(&convo).Error

	if err != nil {
		return domain.Conversation{}, customErrors.ErrResourceNotFound
	}

	return convo, nil
}

func (c *conversationDb) GetUserConversations(ctx context.Context, userID uuid.UUID) ([]domain.Conversation, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return nil, err
	}

	var conversations []domain.Conversation
	err = db.Joins("JOIN messaging.participants p ON p.conversation_id = conversations.id").
		Where("p.user_id = ?", userID).
		Preload("Participants").
		Order("conversations.created_at DESC").
		Find(&conversations).Error

	if err != nil {
		return nil, err
	}

	return conversations, nil
}

func (c *conversationDb) DeleteConversation(ctx context.Context, id uuid.UUID) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	err = db.Delete(&domain.Conversation{}, "id = ?", id).Error
	if err != nil {
		return err
	}

	return nil
}
