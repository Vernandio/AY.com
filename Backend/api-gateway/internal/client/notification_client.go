package client

import (
	"log"
	"os"

	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"google.golang.org/grpc"
)

var NotificationClient pb.NotificationServiceClient

func InitNotificationClient() {
    notifAddr := os.Getenv("NOTIFICATION_SERVICE_ADDR")

    conn, err := grpc.Dial(notifAddr, grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect to notification service: %v", err)
    }

    NotificationClient = pb.NewNotificationServiceClient(conn)
}
