// cmd/client/main.go
package main

import (
	"log"
	"time"
	"context"
	"net"
	"strconv"

	pb "github.com/iKramp/go_llm_chat/internal/messaging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	//    "log"
	// "bufio"
	// "context"
	// "fmt"
	// "os"
	//
	// llama "github.com/liminalpurple/llama-go"
)

type server struct {
	pb.ChatServiceServer
}

func (s *server) Connect(req *pb.ConnectRequest, stream pb.ChatService_ConnectServer) error {
	panic("Connect not implemented")
}

func (s *server) GetHistory(ctx context.Context, req *pb.GetHistoryRequest) (*pb.GetHistoryResponse, error) {
	panic("GetHistory not implemented")
}

func (s *server) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	panic("SendMessage not implemented")
}

func (s *server) ResetConversation(ctx context.Context, req *pb.ResetConversationRequest) (*pb.Empty, error) {
	panic("ResetConversation not implemented")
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

	node_id_suffix := time.Now().UnixNano()

    response, err := client.Register(ctx, &pb.RegisterRequest{
		Node: &pb.NodeInfo{
			NodeId:  "storage" + strconv.FormatInt(node_id_suffix, 10),
			Address: address,
			Type:    pb.NodeType_NODE_TYPE_INFERENCE,
		},
    })
    if err != nil {
        log.Fatalf("RPC failed: %v", err)
    }

    log.Println(response.Storage)

	//send a hearbeat every 5 seconds
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		heartbeatResponse, err := client.Heartbeat(ctx, &pb.HeartbeatRequest{
			NodeId: "storage" + strconv.FormatInt(node_id_suffix, 10),
		})
		if err != nil {
			log.Printf("Heartbeat RPC failed: %v", err)
		} else {
			log.Println("Heartbeat response:", heartbeatResponse.Storage)
		}
	}
}

func main() {
	// Storage server
	lis, err := net.Listen("tcp", ":0")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	address := lis.Addr().String()
	go handleGatewayConnection(address)

	grpcServer := grpc.NewServer()

	pb.RegisterChatServiceServer(grpcServer, &server{})

	log.Println("gRPC server listening on ", address)

	// Start accepting connections
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

// here for reference on how to do llm
// func main() {
// 	if len(os.Args) < 2 {
// 		log.Fatal("usage: go run . /path/to/model.gguf")
// 	}
//
// 	// Print only errors from llama.cpp.
// 	os.Setenv("LLAMA_LOG", "error")
// 	llama.InitLogging()
//
// 	// Load the model weights, run on CPU only
// 	model, err := llama.LoadModel(os.Args[1], llama.WithGPULayers(0))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer model.Close()
//
// 	// Create a new context with a 4096 token context window and 4 threads.
// 	ctx, err := model.NewContext(llama.WithContext(4096), llama.WithThreads(4))
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer ctx.Close()
//
// 	opts := llama.ChatOptions{
// 		MaxTokens:      llama.Int(256),    // Max Answer tokens
// 		EnableThinking: llama.Bool(false), // Disable thinking
// 	}
//
// 	// Create the conversation history and add a system prompt
// 	history := []llama.ChatMessage{
// 		{Role: "system", Content: "You are a helpful assistant. Answer briefly."},
// 	}
//
// 	fmt.Println("Welcome! Type your question and press Enter (Ctrl+D to quit).")
// 	in := bufio.NewScanner(os.Stdin)
// 	fmt.Print("\nyou> ")
// 	for in.Scan() {
// 		text := in.Text()
// 		if text != "" {
// 			// Send the whole history plus the new question, wait for the answer.
// 			question := llama.ChatMessage{Role: "user", Content: text}
// 			reply, err := ctx.Chat(context.Background(), append(history, question), opts)
// 			if err != nil {
// 				log.Printf("chat error: %v", err)
// 			} else {
// 				fmt.Println("bot>", reply.Content)
// 				// Store the question and the answer for the next turn.
// 				answer := llama.ChatMessage{Role: "assistant", Content: reply.Content}
// 				history = append(history, question, answer)
// 			}
// 		}
// 		fmt.Print("\nyou> ")
// 	}
// }
