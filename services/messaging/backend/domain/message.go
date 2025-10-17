package domain

import (
	"github.com/google/uuid"
)

// Message represents a message sent in a conversation
type Message struct {
	DefaultFields
	ID             uuid.UUID    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ConversationID uuid.UUID    `gorm:"type:uuid;not null;index"`
	SenderID       uuid.UUID    `gorm:"type:uuid;not null"`
	Body           string       `gorm:"type:text;not null"`
	Delivered      bool         `gorm:"not null;default:false"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}
