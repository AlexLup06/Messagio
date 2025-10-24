package handler

import (
	"net/http"

	"messaging-app/services/frontend/frontend/src/views/auth"
	"messaging-app/services/shared/helpers/cookie"
	"messaging-app/services/shared/helpers/render"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	router *gin.Engine
}

func NewAuthHandler(
	router *gin.Engine,
) *AuthHandler {
	return &AuthHandler{
		router: router,
	}
}

func (h *AuthHandler) Routes() {
	authRouter := h.router.Group("/auth")

	authRouter.GET("/login", h.loginGET)
	authRouter.GET("/signup", h.signupGET)
	authRouter.GET("/successfull-signup", h.successfullSignupGET)
}

func (h *AuthHandler) loginGET(ctx *gin.Context) {
	loggedIn := cookie.HasAuthCookies(ctx)
	if loggedIn {
		ctx.Redirect(http.StatusFound, "/chats")
		return
	}
	render.Render(ctx, 200, auth.Login())
}

func (h *AuthHandler) signupGET(ctx *gin.Context) {
	loggedIn := cookie.HasAuthCookies(ctx)
	if loggedIn {
		ctx.Redirect(http.StatusFound, "/chats")
		return
	}
	render.Render(ctx, 200, auth.Signup())
}

func (h *AuthHandler) successfullSignupGET(ctx *gin.Context) {
	render.Render(ctx, 200, auth.SuccessfullSignup())
}
