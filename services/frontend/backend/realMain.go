package backend

import (
	"context"
	"fmt"
	"log"

	"github.com/sethvargo/go-envconfig"

	"messaging-app/services/frontend/backend/config"
	"messaging-app/services/frontend/backend/grpc"
	"messaging-app/services/frontend/backend/handler"
	"messaging-app/services/frontend/backend/middleware"
	sharedService "messaging-app/services/shared/service"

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

	messagingClient, grpcConn, err := grpc.NewMessagingClient()
	if err != nil {
		log.Fatalf("failed to connect to messaging gRPC server: %v", err)
	}
	defer grpcConn.Close()

	authClient, grpcConn, err := grpc.NewAuthClient()
	if err != nil {
		log.Fatalf("failed to connect to messaging gRPC server: %v", err)
	}
	defer grpcConn.Close()

	// handlers
	router := gin.Default()
	staticHandler := handler.NewStaticHandler(router)
	homeHandler := handler.NewHomeHandler(router)
	messagingHandler := handler.NewMessagingHandler(router, messagingClient, authClient)
	authHandler := handler.NewAuthHandler(router)

	// static
	staticHandler.Routes(cfg.DevMode)

	// service
	tokenService := sharedService.NewTokenService([]byte(cfg.JWTKey))

	// middleware
	checkHTMXMiddleware := middleware.CheckHTMXRequest()
	setUserInfoMiddleware := middleware.SetUserInfo(tokenService)

	router.Use(checkHTMXMiddleware, setUserInfoMiddleware)

	// Routes
	homeHandler.Routes()
	messagingHandler.Routes()
	authHandler.Routes()

	if err := router.Run(":8080"); err != nil {
		return err
	}

	return nil
}
