package middleware

import (
	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/helpers/ctxHelpers"
	sharedService "messaging-app/services/shared/service"

	"github.com/gin-gonic/gin"
)

func SetUserInfo(tokenService *sharedService.TokenService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		accessCookieString, err := ctx.Cookie(dto.ACCESS_COOKIE.Type)
		if err != nil || accessCookieString == "" {
			ctx.Next()
			return
		}

		userInfo, err := tokenService.ParseUserInfoJWT(accessCookieString)
		if err != nil {
			ctx.Next()
			return
		}

		// give global access to Username and Email; for example for navbar to always show username without hard checking the refresh token
		userInfoContext := ctxHelpers.WithUsernameCtx(ctx.Request.Context(), userInfo.Extra.Username)
		userInfoContext = ctxHelpers.WithEmailCtx(userInfoContext, userInfo.Extra.Email)
		userInfoContext = ctxHelpers.WithUserIdCtx(userInfoContext, userInfo.Extra.UserId)
		userInfoContext = ctxHelpers.WithIsWeekLoggedInCtx(userInfoContext)
		ctx.Request = ctx.Request.WithContext(userInfoContext)

		ctx.Next()
	}
}
