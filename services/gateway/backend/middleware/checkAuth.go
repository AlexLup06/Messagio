package middleware

import (
	// "net/http"
	//
	// "messaging-app/services/messaging/backend/helpers/cookie"
	// "messaging-app/services/messaging/backend/helpers/ctxHelpers"
	// "messaging-app/services/messaging/backend/helpers/token"
	// "messaging-app/services/messaging/backend/repository"

	"context"
	"fmt"
	"net/http"
	"time"

	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/helpers/cookie"
	"messaging-app/services/shared/service"

	"github.com/gin-gonic/gin"
)

func CheckAuth(tokenService *service.TokenService, authProxy http.Handler) gin.HandlerFunc {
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

			fmt.Println("Forwarding request because no access token")
			// Clone request and redirect it to auth refresh endpoint
			req := ctx.Request.Clone(ctx.Request.Context())
			req.URL.Path = "/api/auth/private/refresh"
			req.Method = http.MethodPost
			req.RequestURI = ""

			// Pass original destination so auth knows where to forward afterwards
			req.Header.Set("X-Original-Method", ctx.Request.Method)
			req.Header.Set("X-Original-Path", ctx.Request.URL.Path)

			authProxy.ServeHTTP(ctx.Writer, req)
			ctx.Abort()
			return
		}

		// Case: We have access cookie and access Token. Verify the access token.
		// If there's something wrong with it, it has been tinkered with most likely so no new one
		isValid, _, err := verifyAccessToken(ctx.Request.Context(), accessCookieString, tokenService)
		if !isValid || err != nil {
			cookie.DeleteCookie(ctx, dto.ACCESS_COOKIE.Type)
			ctx.Redirect(http.StatusFound, "/auth/login")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

func verifyAccessToken(ctx context.Context, accessTokenString string, tokenService *service.TokenService) (bool, dto.UserDTO, error) {
	accessToken, err := tokenService.ParseUserInfoJWT(accessTokenString)
	if err != nil {
		return false, dto.UserDTO{}, err
	}

	isValid := accessToken.VerifyExpiresAt(time.Now(), true)

	return isValid, accessToken.Extra, nil
}
