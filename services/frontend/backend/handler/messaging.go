package handler

import (
	"fmt"
	"messaging-app/services/frontend/backend/service"
	"messaging-app/services/frontend/frontend/src/views/components/toast"
	"messaging-app/services/frontend/frontend/src/views/messaging"
	"messaging-app/services/shared/helpers/ctxHelpers"
	"messaging-app/services/shared/helpers/render"
	"messaging-app/services/shared/helpers/timeHelper"
	"messaging-app/services/shared/proto"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// TODO: add some sort of message pop up which shows error messages. let it open for like 10 seconds or let user close it

type MessagingHandler struct {
	router          *gin.Engine
	messagingClient proto.MessagingServiceClient
	authClient      proto.AuthServiceClient
}

func NewMessagingHandler(
	router *gin.Engine,
	messagingClient proto.MessagingServiceClient,
	authClient proto.AuthServiceClient,
) MessagingHandler {
	return MessagingHandler{
		router:          router,
		messagingClient: messagingClient,
		authClient:      authClient,
	}
}

func (m *MessagingHandler) Routes() {
	m.router.GET("/chats", m.conversationsGET)
	m.router.GET("/chats/:conversationId", m.currentConversationGET)
	m.router.GET("/chats/:conversationId/messages", m.messagesGET)
	m.router.GET("/chats/:conversationId/messages/latest", m.newMessagesGET)
	m.router.GET("/chats/updates", m.conversationUpdatesGET)
	m.router.POST("/chats/:conversationId/message", m.sendMessagePOST)

	m.router.POST("/chats/groups/select-user", m.addSelectedUseroGroupCreationPOST)
	m.router.POST("/chats/groups/add-user", m.addUserToGroupPOST)
	m.router.POST("/chats/create/personal", m.createChatPOST)
	m.router.POST("/chats/create/group", m.createGroupPOST)
}

func (m *MessagingHandler) conversationsGET(ctx *gin.Context) {
	userId, ok := ctxHelpers.UserIdCtx(ctx.Request.Context())
	if !ok {
		ctx.Status(http.StatusNotFound)
		return
	}
	username, ok := ctxHelpers.UsernameCtx(ctx.Request.Context())
	if !ok {
		ctx.Status(http.StatusNotFound)
		return
	}

	conversations, err := service.GetConversations(ctx, m.messagingClient, m.authClient, userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, convo := range conversations {
		fmt.Println(convo.IsGroup)
	}

	render.Render(ctx, 200, messaging.Chats(username, conversations, messaging.EmptyChat(), ""))
}

func (m *MessagingHandler) currentConversationGET(ctx *gin.Context) {
	userId, ok := ctxHelpers.UserIdCtx(ctx.Request.Context())
	if !ok {
		ctx.Status(http.StatusFound)
		return
	}

	username, ok := ctxHelpers.UsernameCtx(ctx.Request.Context())
	if !ok {
		ctx.Status(http.StatusFound)
		return
	}

	conversationId := ctx.Param("conversationId")
	respActConv, err := m.messagingClient.GetActiveConversation(ctx, &proto.GetActiveConversationRequest{
		ConversationId: conversationId,
		UserId:         userId,
	})
	if err != nil {
		// ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		ctx.Redirect(http.StatusFound, "/chats")
		return
	}

	firstUnreadMessageId := ""
	for _, m := range respActConv.GetMessages() {
		if timeHelper.IsEarlier(respActConv.GetLastRead(), m.CreatedAt) && userId != m.SenderId {
			firstUnreadMessageId = m.Id
			break
		}
	}

	conversation := respActConv.GetConversation()
	participantIDs := conversation.ParticipantUserIds

	// Get all usernames for participants
	usernamesResp, err := m.authClient.GetUsernames(ctx.Request.Context(), &proto.GetUsernameRequest{
		UserIds: participantIDs,
	})
	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "Error fetching usernames. Try reloading."))
		return
	}

	usernames := make([]string, 0, len(usernamesResp.UsernamesAndIds))
	for _, u := range usernamesResp.UsernamesAndIds {
		usernames = append(usernames, u.Username)
	}

	conversationName := conversation.Name

	if len(participantIDs) == 2 && !conversation.GetIsGroup() {
		for _, UsernamesAndId := range usernamesResp.UsernamesAndIds {
			if UsernamesAndId.UserId != userId {
				conversationName = UsernamesAndId.Username
				break
			}
		}
	}

	userIdToUsername := make(map[string]string, len(usernamesResp.UsernamesAndIds))
	for _, u := range usernamesResp.UsernamesAndIds {
		userIdToUsername[u.UserId] = u.Username
	}

	if ctxHelpers.IsHtmx(ctx) {
		chatSection := messaging.ChatSection(
			firstUnreadMessageId,
			respActConv.GetMessages(),
			userId,
			conversationId,
			conversationName,
			conversation.GetIsGroup(),
			usernames,
			userIdToUsername,
		)
		render.Render(ctx, 200, chatSection)
		return
	}

	conversations, err := service.GetConversations(ctx, m.messagingClient, m.authClient, userId)
	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "Could not fetch chat. Try reloading."))
		return
	}

	conversationNameById := make(map[string]string)
	for _, convo := range conversations {
		conversationNameById[convo.ConversationId] = convo.Name
	}

	render.Render(ctx, 200, messaging.Chats(
		username,
		conversations,
		messaging.ChatSection(
			firstUnreadMessageId,
			respActConv.GetMessages(),
			userId,
			conversationId,
			conversationNameById[conversationId],
			conversation.GetIsGroup(),
			usernames,
			userIdToUsername,
		),
		conversationId))
}

type CreateChatRequest struct {
	Username string `form:"username" binding:"required"`
}

func (m *MessagingHandler) createChatPOST(ctx *gin.Context) {
	var createChatRequest CreateChatRequest
	err := ctx.ShouldBind(&createChatRequest)
	if err != nil {
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	// get the id of the user with the requested username
	resp, err := m.authClient.GetUserId(ctx.Request.Context(), &proto.GetUserIdRequest{
		Username: createChatRequest.Username,
	})

	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "User with that username does not exist."))
		ctx.Status(400)
		return
	}

	userId, ok := ctxHelpers.UserIdCtx(ctx.Request.Context())
	if !ok {
		ctx.Status(http.StatusFound)
		return
	}
	friendUserId := resp.GetUserId()

	createConvResp, err := m.messagingClient.CreateConversation(ctx.Request.Context(), &proto.CreateConversationRequest{
		Name:    "",
		UserIds: []string{userId, friendUserId},
	})
	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "Chat with that user already exists"))
		return
	}

	ctx.Writer.Header().Set("HX-Redirect", "/chats/"+createConvResp.Conversation.Id)
	ctx.Status(http.StatusFound)
}

type CreateGroupRequest struct {
	Name    string   `form:"name" binding:"required"`
	UserIds []string `form:"user_ids" binding:"required"`
}

func (m *MessagingHandler) createGroupPOST(ctx *gin.Context) {
	var createGroupRequest CreateGroupRequest
	err := ctx.ShouldBind(&createGroupRequest)
	if err != nil {
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	if createGroupRequest.Name == "" {
		render.Render(ctx, 400, toast.ToastMessage("error", "A group needs a name!"))
		return
	}

	userId, _ := ctxHelpers.UserIdCtx(ctx.Request.Context())

	createGroupRequest.UserIds = append(createGroupRequest.UserIds, userId)

	createConvResp, err := m.messagingClient.CreateConversation(ctx.Request.Context(), &proto.CreateConversationRequest{
		Name:    createGroupRequest.Name,
		UserIds: createGroupRequest.UserIds,
	})

	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "Error creating group"))

		return
	}

	ctx.Writer.Header().Set("HX-Redirect", "/chats/"+createConvResp.Conversation.Id)
	ctx.Status(http.StatusFound)
}

func (m *MessagingHandler) newMessagesGET(ctx *gin.Context) {
	conversationId := ctx.Param("conversationId")
	lastMessageId := ctx.Query("lastMessageId")
	isGroup := ctx.Query("isGroup") == "true"
	userId, _ := ctxHelpers.UserIdCtx(ctx.Request.Context())

	resp, err := m.messagingClient.GetNewMessages(ctx.Request.Context(), &proto.GetNewMessagesRequest{
		ConversationId: conversationId,
		LastMessageId:  lastMessageId,
		UserId:         userId,
	})
	if err != nil {
		// no new messages. Nothing to append
		render.Render(ctx, 200, messaging.Messages([]*proto.Message{}, userId, "", nil, isGroup))
		return
	}

	messages := resp.Messages

	// ✅ collect all unique sender IDs
	senderIDs := make(map[string]struct{})
	for _, msg := range messages {
		senderIDs[msg.SenderId] = struct{}{}
	}

	// ✅ convert to slice for request
	senderIDSlice := make([]string, 0, len(senderIDs))
	for id := range senderIDs {
		senderIDSlice = append(senderIDSlice, id)
	}

	// ✅ fetch usernames in one RPC call
	usernamesResp, err := m.authClient.GetUsernames(ctx.Request.Context(), &proto.GetUsernameRequest{
		UserIds: senderIDSlice,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// ✅ create map[userID]username
	userIdToUsername := make(map[string]string, len(usernamesResp.UsernamesAndIds))
	for _, u := range usernamesResp.UsernamesAndIds {
		userIdToUsername[u.UserId] = u.Username
	}

	// ✅ pass that map to your template
	render.Render(ctx, 200, messaging.Messages(messages, userId, "", userIdToUsername, isGroup))
}

func (m *MessagingHandler) conversationUpdatesGET(ctx *gin.Context) {
	userId, _ := ctxHelpers.UserIdCtx(ctx.Request.Context())
	currentConversationId := ""
	u, err := url.Parse(ctx.GetHeader("HX-Current-URL"))
	if err == nil {
		parts := strings.Split(u.Path, "/")
		if len(parts) > 2 && parts[1] == "chats" {
			currentConversationId = parts[2]
		}
	}

	conversations, err := service.GetConversations(ctx, m.messagingClient, m.authClient, userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	render.Render(ctx, 200, messaging.ContactList(conversations, currentConversationId))
}

func (m *MessagingHandler) messagesGET(ctx *gin.Context) {

}

type SendMessageRequest struct {
	Content string `form:"content" binding:"required"`
}

func (m *MessagingHandler) sendMessagePOST(ctx *gin.Context) {
	conversationId := ctx.Param("conversationId")
	if conversationId == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "no conversationid"})
		return
	}
	isGroup := ctx.Param("isGroup") == "true"
	userId, _ := ctxHelpers.UserIdCtx(ctx.Request.Context())

	var req SendMessageRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	resp, err := m.messagingClient.SendMessage(ctx.Request.Context(), &proto.SendMessageRequest{
		ConversationId: conversationId,
		SenderId:       userId,
		Content:        req.Content,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	message := resp.GetMessage()

	usernamesResp, err := m.authClient.GetUsernames(ctx.Request.Context(), &proto.GetUsernameRequest{
		UserIds: []string{userId},
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	render.Render(ctx, 200, messaging.Message(
		message.Id,
		message.Content,
		timeHelper.FormatMessageTime(message.CreatedAt),
		usernamesResp.GetUsernamesAndIds()[0].Username,
		message.SenderId,
		userId == message.SenderId,
		isGroup,
	))
}

type SelectUserForGroup struct {
	Username string `form:"username" binding:"required"`
}

func (m *MessagingHandler) addSelectedUseroGroupCreationPOST(ctx *gin.Context) {
	var req SelectUserForGroup
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	userIdResp, err := m.authClient.GetUserId(ctx.Request.Context(), &proto.GetUserIdRequest{
		Username: req.Username,
	})
	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "User with that username does not exist."))
		return
	}
	userId := userIdResp.GetUserId()
	render.Render(ctx, 200, messaging.SelectedUser(userId, req.Username))

}

type AddUserToGroupRequest struct {
	Username       string `form:"username" binding:"required"`
	ConversationId string `form:"conversation_id" binding:"required"`
}

func (m *MessagingHandler) addUserToGroupPOST(ctx *gin.Context) {
	var req AddUserToGroupRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	userIdResp, err := m.authClient.GetUserId(ctx.Request.Context(), &proto.GetUserIdRequest{
		Username: req.Username,
	})
	if err != nil {
		render.Render(ctx, 400, toast.ToastMessage("error", "User with that username does not exist."))
		return
	}
	userId := userIdResp.GetUserId()

	_, err = m.messagingClient.AddUserToGroup(ctx.Request.Context(), &proto.AddUserToGroupRequest{
		UserId:         userId,
		ConversationId: req.ConversationId,
	})
	if err != nil {
		fmt.Printf("error adding user\n")
		render.Render(ctx, 400, toast.ToastMessage("error", "User is already part of this group!"))
		return
	}

	addUserComponent := messaging.AddUser(req.Username)
	toastMessage := toast.ToastMessage("success", "Successfully Added User")

	render.Render(ctx, 200, toast.OOBWrapper(addUserComponent, toastMessage))
}
