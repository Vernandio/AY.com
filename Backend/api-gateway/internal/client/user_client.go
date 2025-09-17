package client

import (
	"log"
	"os"

	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"google.golang.org/grpc"
)

var UserClient pb.UserServiceClient

func InitUserClient() {
    userAddr := os.Getenv("USER_SERVICE_ADDR")

    conn, err := grpc.Dial(userAddr, grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect to user service: %v", err)
    }

    UserClient = pb.NewUserServiceClient(conn)
}
