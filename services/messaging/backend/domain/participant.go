package domain

import (
	"time"
)

// Participant links a user to a conversation
type Participant struct {
	DefaultFields
	ConversationID string       `gorm:"type:uuid;not null;primaryKey"`
	UserID         string       `gorm:"type:uuid;not null;primaryKey"`
	JoinedAt       time.Time    `gorm:"type:timestamptz;default:now()"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

func (Participant) TableName() string {
	return "messaging.participants"
}
