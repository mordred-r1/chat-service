package chatcommandprocessor

import (
	"context"

	"github.com/mordred-r1/chat-service/internal/models"
)

type chatService interface {
	Create(ctx context.Context, chat *models.ChatMessage) error
}

type ChatCommandProcessor struct {
	chatService chatService
}

func NewChatCommandProcessor(chatService chatService) *ChatCommandProcessor {
	return &ChatCommandProcessor{
		chatService: chatService,
	}
}
