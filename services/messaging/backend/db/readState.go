package db

import (
	"context"
	"time"

	"messaging-app/services/messaging/backend/domain"
	"messaging-app/services/messaging/backend/repository"
	customErrors "messaging-app/services/shared/helpers/errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type readStateDb struct{}

// NewReadStateDb returns a new repository instance for ReadState.
func NewReadStateDb() repository.ReadState {
	return &readStateDb{}
}

// UpsertReadState creates or updates the read state for a user in a conversation.
func (r *readStateDb) UpsertReadState(ctx context.Context, conversationID, userID string) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	readState := domain.ReadState{
		ConversationID: conversationID,
		UserID:         userID,
		LastReadAt:     time.Now().UTC(),
	}

	// Use an UPSERT to update if already exists
	err = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "conversation_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"last_read_at", "updated_at"}),
	}).Create(&readState).Error

	return err
}

// GetReadState returns the current read state for a user in a conversation.
func (r *readStateDb) GetReadState(ctx context.Context, conversationID, userID string) (domain.ReadState, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.ReadState{}, err
	}

	var rs domain.ReadState
	err = db.
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		First(&rs).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return domain.ReadState{}, customErrors.ErrResourceNotFound
		}
		return domain.ReadState{}, err
	}

	return rs, nil
}

// DeleteReadState removes a user's read state for a conversation (e.g., on leave or delete).
func (r *readStateDb) DeleteReadState(ctx context.Context, conversationID, userID string) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}

	err = db.
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Delete(&domain.ReadState{}).Error
	if err != nil {
		return err
	}

	return nil
}
