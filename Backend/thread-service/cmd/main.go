package main

import (
	"fmt"
	"log"
	"net"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/config"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/handler"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/service"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/proto"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
    if err := godotenv.Load(); err != nil {
        utils.Logger.Fatal("Error loading .env file")
    }

    utils.InitLogger()
    defer utils.Logger.Sync()
    utils.Logger.Info("Thread Service Started")
    
    cfg := config.Load()

    db, err := config.ConnectDB(cfg)
    if err != nil {
        log.Fatal("Failed to connect to DB:", err)
    }
    
    redisClient := config.ConnectRedis(cfg)
    
    likeRepo := repository.NewLikeRepository(db)
    bookmarkRepo := repository.NewBookmarkRepository(db)
    repostRepo := repository.NewRepostRepository(db)
    threadRepo := repository.NewThreadRepository(db)
    pollVoteRepo := repository.NewPollVoteRepository(db)
    pollRepo := repository.NewPollRepository(db)
    replyRepo := repository.NewReplyRepository(db)
    categoryRepo := repository.NewCategoryRepository(db)
    threadService := service.NewThreadService(replyRepo, likeRepo, bookmarkRepo, repostRepo, pollVoteRepo, pollRepo, threadRepo, categoryRepo, redisClient)

    lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
    if err != nil {
        log.Fatal("Failed to listen:", err)
    }
    
    grpcServer := grpc.NewServer()
    
    pb.RegisterThreadServiceServer(grpcServer, handler.NewThreadHandler(threadService))
    
    log.Printf("gRPC server listening at %v", lis.Addr())
    
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal("Failed to serve:", err)
    }
}
