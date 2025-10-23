package handler

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"messaging-app/services/frontend/frontend/src/views/auth"
	"messaging-app/services/frontend/frontend/src/views/components/toast"
	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/helpers/cookie"
	"messaging-app/services/shared/helpers/ctxHelpers"
	"messaging-app/services/shared/helpers/render"
	"messaging-app/services/shared/helpers/token"

	"messaging-app/services/auth/backend/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	router         *gin.Engine
	authService    *service.AuthService
	sessionService *service.SessionService
}

func NewAuthHandler(
	router *gin.Engine,
	authService *service.AuthService,
	sessionService *service.SessionService,
) *AuthHandler {
	return &AuthHandler{
		router:         router,
		authService:    authService,
		sessionService: sessionService,
	}
}

func (h *AuthHandler) Routes(dbHandleMiddleware gin.HandlerFunc, ensureLoggedInMiddleware gin.HandlerFunc) {
	h.router.Use(func(c *gin.Context) {
		fmt.Println("Auth service got request:", c.Request.Method, c.Request.URL.Path)
		c.Next()
	})
	authRouter := h.router.Group("/api/auth", dbHandleMiddleware)

	authRouter.POST("/public/login", h.loginWithEmailPOST)
	authRouter.POST("/public/google", h.signinWithGooglePOST)
	authRouter.POST("/public/signup", h.signupWithEmailPOST)
	authRouter.POST("/public/logout", h.logoutPOST)

	authRouter.POST("/private/delete-account", h.deleteUserPOST)
	authRouter.POST("/private/update-password", h.updatePasswordPOST)

	authRouter.POST("/private/refresh", h.refreshTokenPOST)
	authRouter.GET("/private/userInfo", h.userInfoGET)
}

func (h *AuthHandler) loginWithEmailPOST(ctx *gin.Context) {
	var loginUserWithEmailRequest service.LoginWithEmailRequest
	err := ctx.ShouldBind(&loginUserWithEmailRequest)
	if err != nil {
		email := ctx.PostForm("email")
		password := ctx.PostForm("password")

		ctxHelpers.SetKV(ctx, "email", email)
		ctxHelpers.SetKV(ctx, "password", password)
		ctxHelpers.SetKV(ctx, "isWrongEmail", "true")

		render.Render(ctx, http.StatusUnprocessableEntity, auth.LoginForm())
		return
	}

	// login user
	userInfo, err := h.authService.LoginWithEmail(ctx.Request.Context(), loginUserWithEmailRequest.Email, loginUserWithEmailRequest.Password)
	if err != nil {
		loginForm := auth.LoginForm()
		toastMessage := toast.ToastMessage("error", "Failed to log in!")

		render.Render(ctx, http.StatusUnprocessableEntity, toast.OOBWrapper(loginForm, toastMessage))
		return
	}

	// create Refresh Token
	refreshToken, err := h.sessionService.CreateRefreshToken(ctx.Request.Context(), userInfo)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.LoginForm())
		return
	}

	// create Access Token
	accessToken, err := h.sessionService.CreateAccessToken(ctx.Request.Context(), userInfo)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.LoginForm())
		return
	}

	rememberUser := false
	if loginUserWithEmailRequest.Remember == "on" {
		rememberUser = true
	}

	cookie.SetCookie(ctx, refreshToken, dto.REFRESH_COOKIE.Type, token.TTLRefreshToken, rememberUser)
	cookie.SetCookie(ctx, accessToken, dto.ACCESS_COOKIE.Type, token.TTLAccessToken, rememberUser)

	ctx.Writer.Header().Set("HX-Redirect", "/chats")
	ctx.Status(http.StatusFound)
}

func (h *AuthHandler) signinWithGooglePOST(ctx *gin.Context) {
	var signInWithGoogle service.SignInWithGoogle
	err := ctx.ShouldBind(&signInWithGoogle)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}

	// CSRF Check
	csrfCookie, err := ctx.Request.Cookie("g_csrf_token")
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}

	if signInWithGoogle.CSRFToken == "" || signInWithGoogle.CSRFToken != csrfCookie.Value {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}

	// 3. Validate the ID token
	payload, err := h.authService.ValidateGoogleIdToken(ctx.Request.Context(), signInWithGoogle.IdToken)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}

	// Create new user or login
	userInfo, err := h.authService.GoogleLogin(ctx.Request.Context(), payload)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}

	// create Refresh Token
	refreshToken, err := h.sessionService.CreateRefreshToken(ctx.Request.Context(), userInfo)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}
	// create Access Token
	accessToken, err := h.sessionService.CreateAccessToken(ctx.Request.Context(), userInfo)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.Login())
		return
	}

	cookie.SetCookie(ctx, refreshToken, dto.REFRESH_COOKIE.Type, token.TTLRefreshToken, true)
	cookie.SetCookie(ctx, accessToken, dto.ACCESS_COOKIE.Type, token.TTLAccessToken, true)

	// ctx.Redirect(http.StatusFound, "/chats")
	ctx.Writer.Header().Set("HX-Redirect", "/chats")
	ctx.Status(200)
}

func (h *AuthHandler) signupWithEmailPOST(ctx *gin.Context) {
	var signUpUserRequest service.SignUpWithEmailRequest
	err := ctx.ShouldBind(&signUpUserRequest)
	if err != nil {
		password := ctx.PostForm("password")
		email := ctx.PostForm("email")
		username := ctx.PostForm("username")

		ctxHelpers.SetKV(ctx, "email", email)
		ctxHelpers.SetKV(ctx, "password", password)
		ctxHelpers.SetKV(ctx, "username", username)
		ctxHelpers.SetKV(ctx, "isWrongEmail", "true")

		render.Render(ctx, http.StatusUnprocessableEntity, auth.SignupForm())
		return
	}

	userInfo, err := h.authService.EmailSignUp(ctx.Request.Context(), signUpUserRequest)
	if err != nil {
		// some other error occoured
		toastMessage := toast.ToastMessage("error", "Failed to sign up! Try a new username or email.")
		render.Render(ctx, http.StatusUnprocessableEntity, toast.OOBWrapper(auth.SignupForm(), toastMessage))
		return
	}

	// add the token to a cookie
	refreshToken, err := h.sessionService.CreateRefreshToken(ctx.Request.Context(), userInfo)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.VerifySignupForm())
		return
	}

	// create Access Token
	accessToken, err := h.sessionService.CreateAccessToken(ctx.Request.Context(), userInfo)
	if err != nil {
		render.Render(ctx, http.StatusUnprocessableEntity, auth.VerifySignupForm())
		return
	}

	cookie.DeleteCookie(ctx, dto.VERIFICATION_COOKIE.Type)
	cookie.SetCookie(ctx, refreshToken, dto.REFRESH_COOKIE.Type, token.TTLRefreshToken, true)
	cookie.SetCookie(ctx, accessToken, dto.ACCESS_COOKIE.Type, token.TTLAccessToken, true)

	// don't do redirect but do a HX-Push-Url and render hidden email form
	ctx.Writer.Header().Set("HX-Redirect", "/auth/successfull-signup")
	ctx.Status(200)
}

func (h *AuthHandler) deleteUserPOST(ctx *gin.Context) {
	// render.Render(ctx, 200, auth.SuccessfullyDeletedUser())
}

func (h *AuthHandler) logoutPOST(ctx *gin.Context) {
	// We have no access cookie, so we check refresh cookie and generate new access token/cookie
	// check refresh token
	cookie.DeleteCookie(ctx, dto.ACCESS_COOKIE.Type)
	cookie.DeleteCookie(ctx, dto.REFRESH_COOKIE.Type)
	ctx.Writer.Header().Set("HX-Redirect", "/")

	refreshCookieString, err := ctx.Cookie(dto.REFRESH_COOKIE.Type)
	if err != nil || refreshCookieString == "" {
		ctx.String(http.StatusUnauthorized, "Refresh Cookie not Set")
		ctx.Abort()
		return
	}

	// check refresh token against the database
	isValid, user, err := h.sessionService.VerifyRefreshToken(ctx.Request.Context(), refreshCookieString)
	if !isValid || err != nil {
		ctx.String(http.StatusUnauthorized, "Refresh Token is not valid")
		ctx.Abort()
		return
	}

	err = h.sessionService.RevokeAllSessions(ctx.Request.Context(), user.UserId)
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
	}
}

func (h *AuthHandler) updatePasswordPOST(ctx *gin.Context) {
	email, ok := ctxHelpers.EmailCtx(ctx.Request.Context())
	if !ok {
		ctx.Redirect(http.StatusFound, "/auth/login")
		return
	}
	ctxHelpers.SetKV(ctx, "email", email)

	var requestUpdatePasswordRequest service.RequestUpdatePasswordRequest
	err := ctx.ShouldBind(&requestUpdatePasswordRequest)
	if err != nil {
		// TODO: Wrong request
		render.Render(ctx, http.StatusUnprocessableEntity, auth.UpdatePasswordForm())
		return
	}

	userInfo, err := h.authService.LoginWithEmail(ctx.Request.Context(), requestUpdatePasswordRequest.Email, requestUpdatePasswordRequest.OldPassword)
	if err != nil {
		// TODO: render form but with keeping new password and saying that old password is wrong
		ctxHelpers.SetKV(ctx, "wrong-old-password", "true")
		ctxHelpers.SetKV(ctx, "new-password", requestUpdatePasswordRequest.NewPassword)
		render.Render(ctx, http.StatusUnprocessableEntity, auth.UpdatePasswordForm())
		return
	}

	err = h.authService.UpdateUserPassword(ctx.Request.Context(), userInfo.UserId, requestUpdatePasswordRequest.NewPassword)
	if err != nil {
		//TODO: say something has gone wrong and they should try another time
		render.Render(ctx, http.StatusUnprocessableEntity, auth.UpdatePasswordForm())
		return
	}

	// show confirm update password
	ctx.Writer.Header().Set("HX-Redirect", "/auth/successfull-update-password")
	ctx.Status(200)
}

func (h *AuthHandler) userInfoGET(ctx *gin.Context) {

}

func (h *AuthHandler) refreshTokenPOST(ctx *gin.Context) {
	refreshCookieString, err := ctx.Cookie(dto.REFRESH_COOKIE.Type)
	if err != nil || refreshCookieString == "" {
		ctx.Redirect(http.StatusFound, "/auth/login")
		ctx.Abort()
		return
	}

	// check refresh token against the database
	isValid, user, err := h.sessionService.VerifyRefreshToken(ctx.Request.Context(), refreshCookieString)
	if !isValid || err != nil {
		ctx.Redirect(http.StatusFound, "/auth/login")
		ctx.Abort()
		return
	}

	// refresh token alive and valid -> generate new Access Token
	accessTokenString, err := h.sessionService.CreateAccessToken(ctx.Request.Context(), user)
	if err != nil {
		ctx.Redirect(http.StatusFound, "/auth/login")
		ctx.Abort()
		return
	}

	cookie.SetCookie(ctx, accessTokenString, dto.ACCESS_COOKIE.Type, token.TTLAccessToken, true)

	var (
		authProxy      = newProxy("http://auth:8080")
		messagingProxy = newProxy("http://messaging:8080")
		frontendProxy  = newProxy("http://frontend:8080")
	)

	// forward the original request
	origPath := ctx.GetHeader("X-Original-Path")
	origMethod := ctx.GetHeader("X-Original-Method")

	var targetProxy http.Handler
	switch {
	case strings.HasPrefix(origPath, "/api/messaging/"):
		targetProxy = messagingProxy
	case strings.HasPrefix(origPath, "/api/auth/"):
		targetProxy = authProxy // forward back to auth service if needed
	default:
		targetProxy = frontendProxy
	}

	// clone original request but with new path + method
	req := ctx.Request.Clone(ctx.Request.Context())
	req.URL.Path = origPath
	req.Method = origMethod

	targetProxy.ServeHTTP(ctx.Writer, req)
}

func newProxy(target string) http.Handler {
	url, err := url.Parse(target)
	if err != nil {
		log.Fatalf("invalid proxy target %s: %v", target, err)
	}
	proxy := httputil.NewSingleHostReverseProxy(url)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = url.Host
	}
	return proxy
}
