// cmd/client/main.go
package main

import (
	"log"
	"time"
	"context"
	"net"

	pb "github.com/iKramp/go_llm_chat/internal/messaging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type server struct {
	pb.StorageServer
}

func handleGatewayConnection(address string) {
	conn, err := grpc.NewClient(
        "localhost:50051",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    if err != nil {
        log.Fatalf("failed to connect: %v", err)
    }
    defer conn.Close()

	// Create client
    client := pb.NewGatewayClient(conn)

    // Call remote procedure
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    response, err := client.Register(ctx, &pb.RegisterRequest{
		Node: &pb.NodeInfo{
			NodeId:  "storage",
			Address: address,
			Type:    pb.NodeType_NODE_TYPE_STORAGE,
		},
    })
    if err != nil {
        log.Fatalf("RPC failed: %v", err)
    }

    log.Println(response.Storage)
}

func main() {
	// Storage server
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	address := lis.Addr().String()
	go handleGatewayConnection(address)

	grpcServer := grpc.NewServer()

	pb.RegisterStorageServer(grpcServer, &server{})

	log.Println("gRPC server listening on :50052")

	// Start accepting connections
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

