package domain

import (
	"time"

	"github.com/google/uuid"
)

// Participant links a user to a conversation
type Participant struct {
	DefaultFields
	ConversationID uuid.UUID    `gorm:"type:uuid;not null;primaryKey"`
	UserID         uuid.UUID    `gorm:"type:uuid;not null;primaryKey"`
	JoinedAt       time.Time    `gorm:"type:timestamptz;default:now()"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}
