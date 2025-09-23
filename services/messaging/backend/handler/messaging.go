package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type MessagingHandler struct{ router *gin.Engine }

func NewMessagingHandler(router *gin.Engine) *MessagingHandler {
	return &MessagingHandler{router: router}
}

func (h *MessagingHandler) Routes(dbHandleMiddleware gin.HandlerFunc, checkIsHTMXMiddleware gin.HandlerFunc) {
	messagingRouter := h.router.Group("/api/messaging", dbHandleMiddleware, checkIsHTMXMiddleware)

	messagingRouter.GET("/", h.home)
}

func (h *MessagingHandler) home(ctx *gin.Context) {
	fmt.Printf("testttt")
}
