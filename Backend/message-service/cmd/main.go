package main

import (
	"fmt"
	"log"
	"net"

	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/config"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/handler"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/service"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/message-service/proto"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
    if err := godotenv.Load(); err != nil {
        utils.Logger.Fatal("Error loading .env file")
    }

    utils.InitLogger()
    defer utils.Logger.Sync()
    utils.Logger.Info("Message Service Started")
    
    cfg := config.Load()

    db, err := config.ConnectDB(cfg)
    if err != nil {
        log.Fatal("Failed to connect to DB:", err)
    }
    
    redisClient := config.ConnectRedis(cfg)
    
    chatRepo := repository.NewChatRepository(db)
	participantRepo := repository.NewParticipantRepository(db)
    messageRepo := repository.NewMessageRepository(db)
    messageService := service.NewMessageService(chatRepo, participantRepo, messageRepo, redisClient)

    lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
    if err != nil {
        log.Fatal("Failed to listen:", err)
    }
    
    grpcServer := grpc.NewServer()
    
    pb.RegisterMessageServiceServer(grpcServer, handler.NewMessageHandler(messageService))
    
    log.Printf("gRPC server listening at %v", lis.Addr())
    
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal("Failed to serve:", err)
    }
}
