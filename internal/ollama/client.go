package ollama

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/ollama/ollama/api"
)

type OllamaClient struct {
	Client *api.Client
	Model  string
}

func NewOllamaClient(model string) (*OllamaClient, error) {
	// Parse URL
	baseURL, err := url.Parse("http://localhost:11434")
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// NewClient sekarang membutuhkan 2 argumen: *url.URL dan *http.Client
	client := api.NewClient(baseURL, http.DefaultClient)

	return &OllamaClient{
		Client: client,
		Model:  model,
	}, nil
}

func (o *OllamaClient) Generate(ctx context.Context, messages []api.Message) (string, error) {
	req := &api.ChatRequest{
		Model:    o.Model,
		Messages: messages,
	}

	log.Println("messages:", messages)

	// Chat sekarang hanya return error, response dikirim via function callback
	var responseContent string

	err := o.Client.Chat(ctx, req, func(resp api.ChatResponse) error {
		responseContent += resp.Message.Content
		return nil
	})

	if err != nil {
		return "", err
	}

	return responseContent, nil
}
