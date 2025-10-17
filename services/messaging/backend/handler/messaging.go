package handler

import (
	"net/http"

	"messaging-app/services/messaging/backend/service"
	"messaging-app/services/shared/dto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MessagingHandler struct {
	router              *gin.Engine
	messageService      *service.MessageService
	conversationService *service.ConversationService
	participantService  *service.ParticipantService
}

func NewMessagingHandler(
	router *gin.Engine,
	messageService *service.MessageService,
	conversationService *service.ConversationService,
	participantService *service.ParticipantService,
) *MessagingHandler {
	return &MessagingHandler{
		router:              router,
		messageService:      messageService,
		conversationService: conversationService,
		participantService:  participantService,
	}
}

// --- ROUTE DEFINITIONS ---

func (h *MessagingHandler) Routes(dbHandleMiddleware gin.HandlerFunc) {
	api := h.router.Group("/api/messaging", dbHandleMiddleware)

	api.POST("/conversations", h.createConversation)
	api.GET("/conversations/:userId", h.getUserConversations)
	api.GET("/conversations/details/:conversationId", h.getConversationDetails)

	api.POST("/conversations/:conversationId/participants", h.addParticipant)
	api.DELETE("/conversations/:conversationId/participants/:userId", h.removeParticipant)

	api.POST("/messages", h.sendMessage)
	api.GET("/messages/:conversationId", h.getMessages)
	api.PUT("/messages/:messageId/delivered", h.markDelivered)
}

// --- HANDLER IMPLEMENTATIONS ---

// CreateConversation
func (h *MessagingHandler) createConversation(ctx *gin.Context) {
	var dto dto.CreateConversationDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	convo, err := h.conversationService.CreateConversation(ctx, dto)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, convo)
}

// GetUserConversations
func (h *MessagingHandler) getUserConversations(ctx *gin.Context) {
	userID, err := uuid.Parse(ctx.Param("userId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	convos, err := h.conversationService.GetUserConversations(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, convos)
}

// GetConversationDetails (messages + participants)
func (h *MessagingHandler) getConversationDetails(ctx *gin.Context) {
	convoID, err := uuid.Parse(ctx.Param("conversationId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid conversation id"})
		return
	}

	convo, err := h.conversationService.GetConversationByID(ctx, convoID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "conversation not found"})
		return
	}

	ctx.JSON(http.StatusOK, convo)
}

// Add participant to conversation
func (h *MessagingHandler) addParticipant(ctx *gin.Context) {
	convoID, err := uuid.Parse(ctx.Param("conversationId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid conversation id"})
		return
	}

	var body struct {
		UserID uuid.UUID `json:"user_id"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.participantService.AddUserToConversation(ctx, convoID, body.UserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}

// Remove participant
func (h *MessagingHandler) removeParticipant(ctx *gin.Context) {
	convoID, err := uuid.Parse(ctx.Param("conversationId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid conversation id"})
		return
	}
	userID, err := uuid.Parse(ctx.Param("userId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	err = h.participantService.RemoveUserFromConversation(ctx, convoID, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}

// Send message
func (h *MessagingHandler) sendMessage(ctx *gin.Context) {
	var dto dto.SendMessageDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	msg, err := h.messageService.SendMessage(ctx, dto)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, msg)
}

// Get messages
func (h *MessagingHandler) getMessages(ctx *gin.Context) {
	convoID, err := uuid.Parse(ctx.Param("conversationId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid conversation id"})
		return
	}

	msgs, err := h.messageService.GetMessages(ctx, convoID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, msgs)
}

// Mark message delivered
func (h *MessagingHandler) markDelivered(ctx *gin.Context) {
	messageID, err := uuid.Parse(ctx.Param("messageId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid message id"})
		return
	}

	err = h.messageService.MarkDelivered(ctx, messageID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusNoContent)
}
