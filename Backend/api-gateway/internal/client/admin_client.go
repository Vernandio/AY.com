package client

import (
	"log"
	"os"

	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"google.golang.org/grpc"
)

var AdminClient pb.AdminServiceClient

func InitAdminClient() {
    adminAddr := os.Getenv("ADMIN_SERVICE_ADDR")

    conn, err := grpc.Dial(adminAddr, grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect to admin service: %v", err)
    }

    AdminClient = pb.NewAdminServiceClient(conn)
}
