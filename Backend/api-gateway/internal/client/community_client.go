package client

import (
	"log"
	"os"

	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"google.golang.org/grpc"
)

var CommunityClient pb.CommunityServiceClient

func InitCommunityClient() {
    communityAddr := os.Getenv("COMMUNITY_SERVICE_ADDR")

    conn, err := grpc.Dial(communityAddr, grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect to community service: %v", err)
    }

    CommunityClient = pb.NewCommunityServiceClient(conn)
}
