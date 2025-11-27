package service

import (
	"chatbot/internal/ollama"
	repository "chatbot/internal/repositories"
	"context"

	"github.com/ollama/ollama/api"
)

type ChatService struct {
	Memory *repository.ConversationMemory
	Client *ollama.OllamaClient
}

func NewChatService(memory *repository.ConversationMemory, client *ollama.OllamaClient) *ChatService {
	return &ChatService{Memory: memory, Client: client}
}

func (s *ChatService) Chat(ctx context.Context, userMessage string) (string, error) {
	// save user message
	s.Memory.Add("user", userMessage)

	// convert repository messages -> ollama message format
	var msgs []api.Message
	for _, m := range s.Memory.GetAll() {
		msgs = append(msgs, api.Message{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	// generate response
	reply, err := s.Client.Generate(ctx, msgs)
	if err != nil {
		return "", err
	}

	// save reply
	s.Memory.Add("assistant", reply)
	return reply, nil
}
