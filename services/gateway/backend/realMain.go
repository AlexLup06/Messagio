package backend

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"messaging-app/services/gateway/backend/config"
	"messaging-app/services/gateway/backend/middleware"
	"messaging-app/services/shared/service"

	"github.com/gin-gonic/gin"
	"github.com/sethvargo/go-envconfig"
)

func RealMain() error {
	cfg := config.Config{}
	if err := envconfig.Process(context.Background(), &cfg); err != nil {
		return fmt.Errorf("can't inject env variables to dbCfg: %w", err)
	}

	if !cfg.DevMode {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// ========= Reverse Proxies =========
	authProxy := newProxy("http://auth:8080")
	frontendProxy := newProxy("http://frontend:8080")

	// ========= Middleware ========
	tokenService := service.NewTokenService([]byte(cfg.JWTKey))
	checkAuthMiddleware := middleware.CheckAuth(tokenService, authProxy)
	// ========= Routes =========

	// --- Auth API ---
	// Block refresh explicitly
	router.Any("/api/auth/private/refresh", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotFound)
	})
	router.Any("/api/auth/private/userInfo", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotFound)
	})

	// Protected auth routes
	router.Any("/api/auth/private/updatePassword", checkAuthMiddleware, gin.WrapH(authProxy))
	router.Any("/api/auth/private/deleteAccount", checkAuthMiddleware, gin.WrapH(authProxy))

	// Catch-all for all OTHER auth routes (login, signup, etc.)
	router.Any("/api/auth/public/*path", gin.WrapH(authProxy))

	// --- Messaging API ---
	// All messaging routes require auth
	// router.Any("/api/messaging/*path", checkAuthMiddleware, gin.WrapH(messagingProxy))

	// --- Frontend ---
	// Root path (no auth)
	router.GET("/", gin.WrapH(frontendProxy))
	router.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(http.StatusNotFound)
	})
	router.GET("/auth/*path", gin.WrapH(frontendProxy))
	router.GET("/static/*path", gin.WrapH(frontendProxy))

	// Everything else → frontend behind auth; tihs also includes messaging which frontend calls as an API
	router.NoRoute(checkAuthMiddleware, gin.WrapH(frontendProxy))

	if err := router.Run(":8080"); err != nil {
		return err
	}
	return nil
}

// newProxy returns a reverse proxy handler to target
func newProxy(target string) *httputil.ReverseProxy {
	targetURL, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = targetURL.Host
	}

	// this is important: copy headers untouched
	proxy.ModifyResponse = func(resp *http.Response) error {
		return nil
	}

	return proxy
}
