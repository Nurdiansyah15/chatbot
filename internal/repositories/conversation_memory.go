package repository

type Message struct {
	Role    string
	Content string
}

type ConversationMemory struct {
	Messages []Message
}

func NewConversationMemory() *ConversationMemory {
	return &ConversationMemory{
		Messages: make([]Message, 0),
	}
}

func (c *ConversationMemory) Add(role, content string) {
	c.Messages = append(c.Messages, Message{Role: role, Content: content})
}

func (c *ConversationMemory) GetAll() []Message {
	return c.Messages
}
