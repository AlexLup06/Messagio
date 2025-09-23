package handler

import (
	"messaging-app/frontend/backend/helpers/render"
	"messaging-app/frontend/frontend/src/views/messaging"

	"github.com/gin-gonic/gin"
)

type MessagingHandler struct{ router *gin.Engine }

func NewMessagingHandler(router *gin.Engine) MessagingHandler {
	return MessagingHandler{router: router}
}

func (p *MessagingHandler) Routes() {
	private := p.router.Group("/private")
	private.GET("", p.private)
}

func (p *MessagingHandler) private(ctx *gin.Context) {
	render.Render(ctx, 200, messaging.Private())
}
