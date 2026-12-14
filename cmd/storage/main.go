// cmd/client/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	pb "github.com/iKramp/go_llm_chat/internal/messaging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	timepb "google.golang.org/protobuf/types/known/timestamppb"
)

type server struct {
	pb.StorageServer
	user_mutex             sync.Mutex
	users_name             map[string]*User //username -> *User
	users_id               map[int64]*User  //user_id -> *User
	user_creation_requests map[string]*UserCreationRequest
}

//chats in ./storage/<user_id>/conversation.json
//users in ./storage//users.json

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	s.user_mutex.Lock()
	defer s.user_mutex.Unlock()

	//try to find matching request
	existing_req, request_exists := s.user_creation_requests[req.RequestId]
	existing_user, user_exists := s.users_name[req.Name]

	if request_exists && user_exists {
		if existing_user.Username == existing_req.Username {
			return existing_user.to_proto(), nil
		} else {
			return nil, fmt.Errorf("Try a different request_id/username") // should not happen, assuming request_id is unique (uuid)
		}
	} else if request_exists && !user_exists {
		return nil, fmt.Errorf("inconsistent state. Try again with a new request id")
	} else if !request_exists && user_exists {
		//not created in this session. Return error, user already exists
		return nil, fmt.Errorf("user already exists. Try a different username")
	} else {
		s.user_creation_requests[req.RequestId] = &UserCreationRequest{
			Username:  req.Name,
			RequestId: req.RequestId,
		}

		// Create a new user
		newUser := &User{
			Username:   req.Name,
			Id:         time.Now().UnixNano(), // Use current timestamp as a unique ID
			UsedTokens: 0,
		}

		s.users_name[newUser.Username] = newUser
		s.users_id[newUser.Id] = newUser

		// Save the new user to file
		user_pointers := make([]*User, 0, len(s.users_name))
		for _, user := range s.users_name {
			user_pointers = append(user_pointers, user)
		}

		err := save_users_to_file(user_pointers)
		if err != nil {
			return nil, err
		}

		return newUser.to_proto(), nil
	}

}

func (s *server) AppendTurn(ctx context.Context, req *pb.AppendTurnRequest) (*pb.AppendTurnResponse, error) {
	s.user_mutex.Lock()
	user, user_exists := s.users_id[req.UserId]
	s.user_mutex.Unlock()

	user.conversation_mutex.Lock()
	defer user.conversation_mutex.Unlock()

	if !user_exists {
		return nil, status.Error(codes.NotFound, "User not found")
	}

	converstion, err := load_conversation_from_file(req.UserId)
	if err != nil {
		return nil, err
	}

	for _, turn := range converstion.Turns {
		if turn.Request_id == req.RequestId {
			return &pb.AppendTurnResponse{
				Turn: &pb.Turn{
					Seq:           turn.Seq,
					UserText:      turn.User_content,
					AssistantText: turn.Llm_response,
					CreatedAt:     &timepb.Timestamp{Seconds: turn.Timestamp, Nanos: 0},
				},
				Usage: &pb.TokenUsage{
					PromptTokens: turn.User_tokens,
					AnswerTokens: turn.Answer_tokens,
					TotalTokens:  user.UsedTokens,
				},
				Duplicate: true,
			}, nil
		}
	}

	new_turn := Turn{
		Timestamp:     time.Now().Unix(),
		Seq:           user.Turn_counter,
		User_content:  req.UserText,
		Llm_response:  req.AssistantText,
		Request_id:    req.RequestId,
		User_tokens:   req.PromptTokens,
		Answer_tokens: req.AnswerTokens,
	}

	converstion.append_turn(new_turn)
	user.Turn_counter += 1
	user.UsedTokens += int64(req.PromptTokens + req.AnswerTokens)

	err = save_conversation_to_file(req.UserId, converstion)
	if err != nil {
		return nil, err
	}

	return &pb.AppendTurnResponse{
		Turn: new_turn.to_proto(),
		Usage: &pb.TokenUsage{
			PromptTokens: req.PromptTokens,
			AnswerTokens: req.AnswerTokens,
			TotalTokens:  user.UsedTokens,
		},
		Duplicate: false,
	}, nil
}

func (s *server) ResetConversation(ctx context.Context, req *pb.ResetConversationRequest) (*emptypb.Empty, error) {
	s.user_mutex.Lock()
	user, user_exists := s.users_id[req.UserId]
	s.user_mutex.Unlock()

	if !user_exists {
		return nil, status.Error(codes.NotFound, "User not found")
	}

	user.conversation_mutex.Lock()
	defer user.conversation_mutex.Unlock()

	fresh_conversation := &Conversation{}
	err := save_conversation_to_file(req.UserId, fresh_conversation)
	if err != nil {
		return nil, err
	}

	//keep token usage and turn counter
	return &emptypb.Empty{}, nil
}

func (s *server) GetHistory(ctx context.Context, req *pb.GetHistoryRequest) (*pb.GetHistoryResponse, error) {
	s.user_mutex.Lock()
	user, user_exists := s.users_id[req.UserId]
	s.user_mutex.Unlock()

	if !user_exists {
		return nil, status.Error(codes.NotFound, "User not found")
	}

	user.conversation_mutex.Lock()
	defer user.conversation_mutex.Unlock()

	conversation, err := load_conversation_from_file(req.UserId)
	if err != nil {
		return nil, err
	}

	history := make([]*pb.Turn, len(conversation.Turns))
	for i, turn := range conversation.Turns {
		history[i] = turn.to_proto()
	}

	return &pb.GetHistoryResponse{
		Turns: history,
	}, nil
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

	server := &server{
		users_name:             make(map[string]*User),
		users_id:               make(map[int64]*User),
		user_creation_requests: make(map[string]*UserCreationRequest),
	}

	existing_users, err := load_users_from_file()
	if err != nil {
		log.Fatalf("failed to load users from file: %v", err)
	}

	for i := range existing_users {
		user := &existing_users[i]
		server.users_name[user.Username] = user
		server.users_id[user.Id] = user
	}

	pb.RegisterStorageServer(grpcServer, server)

	log.Println("gRPC server listening on :50052")

	// Start accepting connections
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
