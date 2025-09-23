package backend

import (
	"context"
	"fmt"

	"github.com/sethvargo/go-envconfig"

	"messaging-app/frontend/backend/config"
	"messaging-app/frontend/backend/handler"
	"messaging-app/frontend/backend/middleware"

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

	// handlers
	router := gin.Default()
	staticHandler := handler.NewStaticHandler(router)
	homeHandler := handler.NewHomeHandler(router)
	messagingHandler := handler.NewMessagingHandler(router)
	authHandler := handler.NewAuthHandler(router)

	// static
	staticHandler.Routes(cfg.DevMode)

	// middleware
	checkHTMXMiddleware := middleware.CheckHTMXRequest()

	router.Use(checkHTMXMiddleware)

	// Routes
	homeHandler.Routes()
	messagingHandler.Routes()
	authHandler.Routes()

	if err := router.Run(":8080"); err != nil {
		return err
	}

	return nil
}
