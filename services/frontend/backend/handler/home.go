package handler

import (
	homepage "messaging-app/services/frontend/frontend/src/views/home"
	"messaging-app/services/shared/helpers/render"

	"github.com/gin-gonic/gin"
)

type HomeHandler struct{ router *gin.Engine }

func NewHomeHandler(router *gin.Engine) *HomeHandler {
	return &HomeHandler{router: router}
}

func (h *HomeHandler) Routes() {
	h.router.GET("/", h.landingpage)
}

func (h *HomeHandler) landingpage(ctx *gin.Context) {
	render.Render(ctx, 200, homepage.Homepage())
}
