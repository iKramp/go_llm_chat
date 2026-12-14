package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	pb "github.com/iKramp/go_llm_chat/internal/messaging"
	timepb "google.golang.org/protobuf/types/known/timestamppb"
)

const storage_dir = "storage"
const users_file_path = "users.json"
const conversation_file_name = "conversation.json"

type User struct {
	Username           string `json:"username"`
	Id                 int64  `json:"id"`
	UsedTokens         int64  `json:"used_tokens"`
	conversation_mutex sync.Mutex
	Turn_counter 	  int64  `json:"turn_counter"`
}

type UserCreationRequest struct {
	Username  string `json:"username"`
	RequestId string `json:"request_id"`
}

func (u *User) to_proto() *pb.User {
	return &pb.User{
		Name: u.Username,
		Id:   u.Id,
	}
}

type Turn struct {
	Seq           int64  `json:"seq"`
	User_content  string `json:"content"`
	Llm_response  string `json:"response"`
	Timestamp     int64  `json:"timestamp"`
	Request_id    string `json:"request_id"`
	User_tokens   int32  `json:"user_tokens"`
	Answer_tokens int32  `json:"answer_tokens"`
}

func (t *Turn) to_proto() *pb.Turn {
	return &pb.Turn{
		Seq:           t.Seq,
		UserText:      t.User_content,
		AssistantText: t.Llm_response,
		CreatedAt:     &timepb.Timestamp{Seconds: t.Timestamp, Nanos: 0},
	}
}

type Conversation struct {
	Turns []Turn `json:"turns"`
}

func (c *Conversation) append_turn(turn Turn) {
	c.Turns = append(c.Turns, turn)
}

func (c *Conversation) reset() {
	c.Turns = []Turn{}
}

func (c *Conversation) get_history() []Turn {
	return c.Turns
}

func save_users_to_file(users []*User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}

	err = os.MkdirAll(storage_dir, os.ModePerm)
	if err != nil {
		return err
	}

	err = os.WriteFile(filepath.Join(storage_dir, users_file_path), data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func load_users_from_file() ([]User, error) {
	filePath := filepath.Join(storage_dir, users_file_path)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return []User{}, nil
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var users []User
	err = json.Unmarshal(data, &users)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func save_conversation_to_file(user_id int64, conversation *Conversation) error {
	data, err := json.MarshalIndent(conversation, "", "  ")
	if err != nil {
		return err
	}

	userDir := filepath.Join(storage_dir, strconv.FormatInt(user_id, 16))
	err = os.MkdirAll(userDir, os.ModePerm)
	if err != nil {
		return err
	}

	err = os.WriteFile(filepath.Join(userDir, conversation_file_name), data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func load_conversation_from_file(user_id int64) (*Conversation, error) {
	filePath := filepath.Join(storage_dir, strconv.FormatInt(user_id, 16), conversation_file_name)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return &Conversation{Turns: []Turn{}}, nil
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var conversation Conversation
	err = json.Unmarshal(data, &conversation)
	if err != nil {
		return nil, err
	}

	return &conversation, nil
}
