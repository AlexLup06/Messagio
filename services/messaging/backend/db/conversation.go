package db

import (
	"context"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"

	customErrors "messaging-app/services/shared/helpers/errors"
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

func (c *conversationDb) GetConversationByID(ctx context.Context, id string) (domain.Conversation, error) {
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

func (c *conversationDb) GetUserConversations(ctx context.Context, userID string) ([]domain.Conversation, error) {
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

func (c *conversationDb) DeleteConversation(ctx context.Context, id string) error {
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

func (c *conversationDb) GetPrivateConversationByUsers(ctx context.Context, user1ID, user2ID string) (domain.Conversation, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.Conversation{}, err
	}

	var convo domain.Conversation
	err = db.
		Joins("JOIN messaging.participants p1 ON p1.conversation_id = conversations.id").
		Joins("JOIN messaging.participants p2 ON p2.conversation_id = conversations.id").
		Where("p1.user_id = ? AND p2.user_id = ? AND conversations.is_group = false", user1ID, user2ID).
		Preload("Participants").
		First(&convo).Error

	if err != nil {
		return domain.Conversation{}, customErrors.ErrResourceNotFound
	}

	return convo, nil
}

func (c *conversationDb) GetUnreadInfoForUser(ctx context.Context, userID string) ([]domain.ConversationUnreadInfo, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return nil, err
	}

	var result []domain.ConversationUnreadInfo

	err = db.Table("messaging.conversations AS c").
		Select(`
			c.id AS conversation_id,
			MAX(m.created_at) AS last_message_at,
			CASE
				WHEN MAX(m.created_at) > COALESCE(rs.last_read_at, 'epoch'::timestamptz)
				THEN true
				ELSE false
			END AS has_new_messages
		`).
		Joins("JOIN messaging.participants AS p ON p.conversation_id = c.id").
		Joins("LEFT JOIN messaging.read_states AS rs ON rs.conversation_id = c.id AND rs.user_id = p.user_id").
		Joins("LEFT JOIN messaging.messages AS m ON m.conversation_id = c.id AND m.sender_id <> ?", userID).
		Where("p.user_id = ?", userID).
		Group("c.id, rs.last_read_at").
		Scan(&result).Error

	return result, err
}
