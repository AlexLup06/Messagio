package backend

import (
	"context"
	"fmt"
	"log"

	"messaging-app/services/messaging/backend/config"
	"messaging-app/services/messaging/backend/db"
	"messaging-app/services/messaging/backend/grpc"
	"messaging-app/services/messaging/backend/handler"
	"messaging-app/services/messaging/backend/service"

	"github.com/sethvargo/go-envconfig"

	"messaging-app/services/messaging/backend/middleware"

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
	messageDb := db.NewMessageDb()
	participantDb := db.NewParticipantDb()
	conversationDb := db.NewConversationDb()
	readStateDb := db.NewReadStateDb()

	// services
	conversationService := service.NewConversationService(conversationDb, participantDb, readStateDb)
	messageService := service.NewMessageService(messageDb, participantDb, conversationDb, readStateDb)
	participantService := service.NewParticipantService(participantDb, conversationDb, readStateDb)

	// handlers
	router := gin.Default()
	messagingHandler := handler.NewMessagingHandler(router, messageService, conversationService, participantService)

	// middleware
	dbHandleMiddleware := middleware.InjectDbHandle(contextDb)

	// Routes
	messagingHandler.Routes(dbHandleMiddleware)

	go func() {
		if err := grpc.RunGRPCServer(messageService, conversationService, participantService, contextDb); err != nil {
			log.Fatalf("failed to run gRPC server: %v", err)
		}
	}()

	if err := router.Run(":8080"); err != nil {
		return err
	}

	return nil
}
