package dto

type CreateConversationDTO struct {
	Name    string   `json:"name"`     // optional (nil for private 1:1 chats)
	UserIDs []string `json:"user_ids"` // participants
}

type SendMessageDTO struct {
	ConversationID string `json:"conversation_id"`
	SenderID       string `json:"sender_id"`
	Body           string `json:"body"`
}

type UserDTO struct {
	UserId   string
	Username string
	Email    string
}

type ConversationInfoDTO struct {
	Name           string
	ConversationId string
	HasNewMessages bool
	ParticipantId  string
	IsGroup        bool
}
