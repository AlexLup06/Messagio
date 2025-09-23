package backend

import (
	"context"
	"fmt"

	"messaging-app/messaging/backend/config"
	"messaging-app/messaging/backend/db"
	"messaging-app/messaging/backend/handler"

	"github.com/sethvargo/go-envconfig"

	"messaging-app/messaging/backend/middleware"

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

	// services

	// handlers
	router := gin.Default()
	messagingHandler := handler.NewMessagingHandler(router)

	// middleware
	checkHTMXMiddleware := middleware.CheckHTMXRequest()
	dbHandleMiddleware := middleware.InjectDbHandle(contextDb)

	router.Use(checkHTMXMiddleware)

	// Routes
	messagingHandler.Routes(dbHandleMiddleware, checkHTMXMiddleware)

	if err := router.Run(":8080"); err != nil {
		return err
	}

	return nil
}
