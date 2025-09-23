package middleware

import (
	// "net/http"
	//
	// "messaging-app/messaging/backend/helpers/cookie"
	// "messaging-app/messaging/backend/helpers/ctxHelpers"
	// "messaging-app/messaging/backend/helpers/token"
	// "messaging-app/messaging/backend/repository"

	"github.com/gin-gonic/gin"
)

func EnsureLoggedIn() gin.HandlerFunc {
	return func(ctx *gin.Context) {

		ctx.Next()
	}
}
