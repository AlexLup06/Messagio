package dto

import "github.com/google/uuid"

type CreateConversationDTO struct {
	Name    *string     `json:"name"`     // optional (nil for private 1:1 chats)
	UserIDs []uuid.UUID `json:"user_ids"` // participants
}

type SendMessageDTO struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	SenderID       uuid.UUID `json:"sender_id"`
	Body           string    `json:"body"`
}

type UserDTO struct {
	UserId   string
	Username string
	Email    string
}
