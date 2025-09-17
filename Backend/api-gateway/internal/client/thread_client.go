package client

import (
	"log"
	"os"

	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"google.golang.org/grpc"
)

var ThreadClient pb.ThreadServiceClient

func InitThreadClient() {
    threadAddr := os.Getenv("THREAD_SERVICE_ADDR")
    
    conn, err := grpc.Dial(threadAddr, grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect to thread service: %v", err)
    }

    ThreadClient = pb.NewThreadServiceClient(conn)
}
