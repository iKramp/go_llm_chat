// cmd/client/main.go
package main

import (
    "log"

    "github.com/iKramp/go_llm_chat/internal/messaging"
)

func main() {
	msg := messaging.Message{
		ID:      "1",
		Content: "Hello, World! From storage",
	}

	log.Printf("Message ID: %s, Content: %s", msg.ID, msg.Content)
}

