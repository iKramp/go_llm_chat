// cmd/client/main.go
package main

import (
	"log"
	"net"
	"context"

	pb "github.com/iKramp/go_llm_chat/internal/messaging"
	"google.golang.org/grpc"
)

type server struct {
    pb.GatewayServer
}

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	panic("CreateUser not implemented")
}

func (s *server) GetServingNode(ctx context.Context, req *pb.ServingNodeRequest) (*pb.ServingNodeResponse, error) {
	panic("GetServingNode not implemented")
}

func (s *server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.ClusterState, error) {
	panic("Register not implemented")
}

func (s *server) HeartBeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.ClusterState, error) {
	panic("HeartBeat not implemented")
}

func main() {
	// Listen on TCP port 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterGatewayServer(grpcServer, &server{})

	log.Println("gRPC server listening on :50051")

    // Start accepting connections
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
