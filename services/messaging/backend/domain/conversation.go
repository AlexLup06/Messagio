package domain

import (
	"github.com/google/uuid"
)

// Conversation represents a chat thread (group or 1:1)
type Conversation struct {
	DefaultFields
	ID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name    *string   `gorm:"type:varchar(100)"` // nullable for 1:1 chats
	IsGroup bool      `gorm:"not null;default:false"`

	Participants []Participant `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
	Messages     []Message     `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}
