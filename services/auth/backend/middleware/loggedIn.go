package middleware

import (
	"net/http"

	"messaging-app/services/auth/backend/service"
	"messaging-app/services/frontend/backend/helpers/ctxHelpers"
	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/helpers/cookie"
	"messaging-app/services/shared/helpers/token"

	"github.com/gin-gonic/gin"
)

func EnsureLoggedIn(sessionService *service.SessionService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		accessCookieString, err := ctx.Cookie(dto.ACCESS_COOKIE.Type)

		// Case: We have no access cookie, so we check refresh cookie and generate new access token/cookie
		if err != nil || accessCookieString == "" {
			// check refresh token
			refreshCookieString, err := ctx.Cookie(dto.REFRESH_COOKIE.Type)
			if err != nil || refreshCookieString == "" {
				ctx.Redirect(http.StatusFound, "/auth/login")
				ctx.Abort()
				return
			}

			// check refresh token against the database
			isValid, user, err := sessionService.VerifyRefreshToken(ctx.Request.Context(), refreshCookieString)
			if !isValid || err != nil {
				ctx.Redirect(http.StatusFound, "/auth/login")
				ctx.Abort()
				return
			}

			// refresh token alive and valid -> generate new Access Token
			accessTokenString, err := sessionService.CreateAccessToken(ctx.Request.Context(), user)
			if err != nil {
				ctx.Redirect(http.StatusFound, "/auth/login")
				ctx.Abort()
				return
			}
			cookie.SetCookie(ctx, accessTokenString, dto.ACCESS_COOKIE.Type, token.TTLAccessToken, true)
			ctx.Next()
			return
		}

		// Case: We have access cookie and access Token. Verify the access token.
		// If there's something wrong with it, it has been tinkered with most likely so no new one
		isValid, userInfo, err := sessionService.VerifyAccessToken(ctx.Request.Context(), accessCookieString)
		if !isValid || err != nil {
			// ctx.String(http.StatusUnauthorized, "Access Token not valid")
			ctx.Redirect(http.StatusFound, "/auth/login")
			ctx.Abort()
			return
		}

		loggedInCtx := ctxHelpers.WithIsLoggedInCtx(ctx.Request.Context())
		if userInfo.UserId != "" {
			loggedInCtx = ctxHelpers.WithUserIdCtx(loggedInCtx, userInfo.UserId)
			loggedInCtx = ctxHelpers.WithEmailCtx(loggedInCtx, userInfo.Email)
			loggedInCtx = ctxHelpers.WithUsernameCtx(loggedInCtx, userInfo.Username)
		}
		ctx.Request = ctx.Request.WithContext(loggedInCtx)

		ctx.Next()
	}
}
