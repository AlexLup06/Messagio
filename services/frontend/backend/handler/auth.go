package handler

import (
	"net/http"

	"messaging-app/frontend/backend/helpers/ctxHelpers"
	"messaging-app/frontend/frontend/src/views/auth"

	"messaging-app/frontend/backend/helpers/render"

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
	authRouter.GET("/update-password", h.updatePasswordGET)
	authRouter.GET("/successfull-update-password", h.successfullUpdatePasswordGET)
}

func (h *AuthHandler) loginGET(ctx *gin.Context) {
	weekLoggedIn := ctxHelpers.IsWeekLoggedInCtx(ctx.Request.Context())
	if weekLoggedIn {
		ctx.Redirect(http.StatusFound, "/private")
		return
	}
	render.Render(ctx, 200, auth.Login())
}

func (h *AuthHandler) signupGET(ctx *gin.Context) {
	weekLoggedIn := ctxHelpers.IsWeekLoggedInCtx(ctx.Request.Context())
	if weekLoggedIn {
		ctx.Redirect(http.StatusFound, "/private")
		return
	}
	render.Render(ctx, 200, auth.Signup())
}

func (h *AuthHandler) successfullSignupGET(ctx *gin.Context) {
	render.Render(ctx, 200, auth.SuccessfullSignup())
	return
}

func (h *AuthHandler) updatePasswordGET(ctx *gin.Context) {
	email, ok := ctxHelpers.EmailCtx(ctx.Request.Context())
	if !ok {
		ctx.Redirect(http.StatusFound, "/auth/login")
		return
	}
	ctxHelpers.SetKV(ctx, "email", email)
	render.Render(ctx, 200, auth.UpdatePassword())
	return
}

func (h *AuthHandler) successfullUpdatePasswordGET(ctx *gin.Context) {
	render.Render(ctx, 200, auth.SuccessfullUpdatePassword())
	return
}
