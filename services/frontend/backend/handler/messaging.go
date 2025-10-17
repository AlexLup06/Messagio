package handler

import (
	"messaging-app/services/frontend/backend/helpers/render"
	"messaging-app/services/frontend/frontend/src/views/messaging"
	"messaging-app/services/shared/proto"

	"github.com/gin-gonic/gin"
)

type MessagingHandler struct {
	router          *gin.Engine
	messagingClient proto.MessagingServiceClient
}

func NewMessagingHandler(
	router *gin.Engine,
	messagingClient proto.MessagingServiceClient,
) MessagingHandler {
	return MessagingHandler{
		router:          router,
		messagingClient: messagingClient,
	}
}

func (m *MessagingHandler) Routes() {
	m.router.GET("conversations", m.conversations)
	m.router.GET("conversations/:conversationId", m.currentConversation)
	m.router.GET("conversations/:conversationId/messages", m.messages)
}

func (m *MessagingHandler) conversations(ctx *gin.Context) {
	contacts := []string{"Bob", "Alice", "Tim"}
	render.Render(ctx, 200, messaging.Chats(contacts))
}

func (m *MessagingHandler) currentConversation(ctx *gin.Context) {
	// get the id of the user who is making the request
	userId := ""

	// get all messages for the conversatioin - here we also get the senderId
	messages := []string{}

	// get all the userIds which we have collected so far
	userIds := []string{}

	// get the ids of the group participants
	groupParticipantIds := []string{}

	// if is NOT htmx request
	if false {
		// get all conversations
		conversations := []string{}

		// append all new Ids from the conversation if it is a group
		userIds = append(userIds, conversations...)
		// get the names of the userIds from the auth service
		// ...

		//get the contacts on the side
		contacts := []string{"Bob", "Alice", "Tim"}
		// also get the names of the user Ids that are participants we need userId and username
		groupParticipants := []string{"Bob", "Alice", "Tim"}

		render.Render(ctx, 200, messaging.CurrentConversation(contacts, messages, userId, groupParticipants))
		return
	}

	// get names of groupparticipants
	// namesGroupParticipants := m.userSerivce.get
	render.Render(ctx, 200, messaging.CurrentConversation([]string{}, messages, userId, groupParticipantIds))

}

func (m *MessagingHandler) messages(ctx *gin.Context) {
	render.Render(ctx, 200, messaging.Messages([]string{}, ""))
}
