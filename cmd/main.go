package main

import (
	handler "chatbot/internal/handlers"
	"chatbot/internal/ollama"
	repository "chatbot/internal/repositories"
	service "chatbot/internal/services"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// components
	memory := repository.NewConversationMemory()

	client, err := ollama.NewOllamaClient("qwen2:7b")
	if err != nil {
		log.Fatal(err)
	}
	chatService := service.NewChatService(memory, client)
	chatHandler := handler.NewChatHandler(chatService)

	// routes
	r := gin.Default()
	r.POST("/chat", chatHandler.Chat)

	r.Run(":1111")
}
