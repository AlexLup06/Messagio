package domain

import "time"

// Conversation represents a chat thread (group or 1:1)
type Conversation struct {
	DefaultFields
	Name    *string `gorm:"type:varchar(100)"` // nullable for 1:1 chats
	IsGroup bool    `gorm:"not null;default:false"`

	Participants []Participant `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
	Messages     []Message     `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

func (Conversation) TableName() string {
	return "messaging.conversations"
}

type ConversationUnreadInfo struct {
	ConversationID string    `gorm:"column:conversation_id"`
	LastMessageAt  time.Time `gorm:"column:last_message_at"`
	HasNewMessages bool      `gorm:"column:has_new_messages"`
}
