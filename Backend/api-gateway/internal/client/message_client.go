package client

import (
	"log"
	"os"

	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"google.golang.org/grpc"
)

var MessageClient pb.MessageServiceClient

func InitMessageClient() {
    messageAddr := os.Getenv("MESSAGE_SERVICE_ADDR")

    conn, err := grpc.Dial(messageAddr, grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect to message service: %v", err)
    }

    MessageClient = pb.NewMessageServiceClient(conn)
}
