package domain

// Message represents a message sent in a conversation
type Message struct {
	DefaultFields
	ConversationID string       `gorm:"type:uuid;not null;index"`
	SenderID       string       `gorm:"type:uuid;not null"`
	Body           string       `gorm:"type:text;not null"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

func (Message) TableName() string {
	return "messaging.messages"
}
