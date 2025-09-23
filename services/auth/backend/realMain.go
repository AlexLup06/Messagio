package backend

import (
	"context"
	"fmt"

	"messaging-app/auth/backend/config"
	"messaging-app/auth/backend/db"
	"messaging-app/auth/backend/handler"
	"messaging-app/auth/backend/service"

	"github.com/sethvargo/go-envconfig"

	"messaging-app/auth/backend/middleware"

	"github.com/gin-gonic/gin"
)

func RealMain() error {

	cfg := config.Config{}
	if err := envconfig.Process(context.Background(), &cfg); err != nil {
		return fmt.Errorf("can't inject env variables to dbCfg: %w", err)
	}

	if !cfg.DevMode {
		gin.SetMode(gin.ReleaseMode)
	}

	// Init db
	dbClient, err := db.NewClient(cfg.DbConfig)
	if err != nil {
		return fmt.Errorf("can't create new db: %w", err)
	}
	contextDb := db.NewContextDb(dbClient.GormDb())

	// storage
	sessionsDb := db.NewSessionDb()
	userDb := db.NewUserDb()
	authDb := db.NewAuthDb()

	// services
	tokenService := service.NewTokenService([]byte(cfg.JWTKey))
	userService := service.NewUserService(userDb)
	sessionService := service.NewSessionService(sessionsDb, tokenService)
	authService := service.NewAuthService(cfg.GoogleClientId, authDb, userService, tokenService)

	// handlers
	router := gin.Default()
	authHandler := handler.NewAuthHandler(
		router,
		authService,
		sessionService,
	)

	// middleware
	// gzipMiddleware := gzip.Gzip(gzip.DefaultCompression)
	checkHTMXMiddleware := middleware.CheckHTMXRequest()
	dbHandleMiddleware := middleware.InjectDbHandle(contextDb)
	ensureLoggedInMiddleware := middleware.EnsureLoggedIn(sessionService)
	setUserInfoMiddleware := middleware.SetUserInfo(sessionService)

	router.Use(checkHTMXMiddleware)
	router.Use(setUserInfoMiddleware)
	// router.Use(gzipMiddleware)

	// Routes
	authHandler.Routes(dbHandleMiddleware, ensureLoggedInMiddleware)

	if err := router.Run(":8080"); err != nil {
		return err
	}

	return nil
}
