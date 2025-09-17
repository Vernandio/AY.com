package main

import (
	"fmt"
	"log"
	"net"

	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/config"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/handler"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/service"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/community-service/proto"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
    if err := godotenv.Load(); err != nil {
        utils.Logger.Fatal("Error loading .env file")
    }

    utils.InitLogger()
    defer utils.Logger.Sync()
    utils.Logger.Info("Community Service Started")
    
    cfg := config.Load()

    db, err := config.ConnectDB(cfg)
    if err != nil {
        log.Fatal("Failed to connect to DB:", err)
    }
    
    redisClient := config.ConnectRedis(cfg)
    
    communityRepo := repository.NewCommunityRepository(db)
	communityParticipantRepo := repository.NewCommunityParticipantRepository(db)
    categoryRepo := repository.NewCategoryRepository(db)
    communityService := service.NewCommunityService(communityRepo, communityParticipantRepo, categoryRepo, redisClient)

    lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
    if err != nil {
        log.Fatal("Failed to listen:", err)
    }
    
    grpcServer := grpc.NewServer()
    
    pb.RegisterCommunityServiceServer(grpcServer, handler.NewCommunityHandler(communityService))
    
    log.Printf("gRPC server listening at %v", lis.Addr())
    
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal("Failed to serve:", err)
    }
}
