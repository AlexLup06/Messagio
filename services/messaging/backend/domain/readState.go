package domain

import (
	"time"
)

type ReadState struct {
	DefaultFields
	ConversationID string       `gorm:"type:uuid;not null"`
	UserID         string       `gorm:"type:uuid;not null"`
	LastReadAt     time.Time    `gorm:"type:timestamptz;not null;default:now()"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

func (ReadState) TableName() string {
	return "messaging.read_states"
}
