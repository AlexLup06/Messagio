package middleware

import (
	"messaging-app/auth/backend/helpers/ctxHelpers"
	"messaging-app/auth/backend/repository"
	"messaging-app/auth/backend/service"

	"github.com/gin-gonic/gin"
)

// TODO: make more efficient with just cookie?
func SetUserInfo(sessionService *service.SessionService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		accessCookieString, err := ctx.Cookie(repository.ACCESS_COOKIE.Type)
		if err != nil || accessCookieString == "" {
			ctx.Next()
			return
		}

		userInfo, err := sessionService.ParseUserInfo(accessCookieString)
		if err != nil {
			ctx.Next()
			return
		}

		// give global access to Username and Email; for example for navbar to always show username without hard checking the refresh token
		userInfoContext := ctxHelpers.WithUsernameCtx(ctx.Request.Context(), userInfo.Username)
		userInfoContext = ctxHelpers.WithEmailCtx(userInfoContext, userInfo.Email)
		userInfoContext = ctxHelpers.WithIsWeekLoggedInCtx(userInfoContext)
		ctx.Request = ctx.Request.WithContext(userInfoContext)

		ctx.Next()
	}
}
