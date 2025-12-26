package chatservice

import (
	"context"

	"github.com/mordred-r1/chat-service/internal/models"
)

type chatStorage interface {
	Create(ctx context.Context, room *models.ChatMessage) error
	Get(ctx context.Context, id string) (*models.ChatMessage, error)
	Update(ctx context.Context, room *models.ChatMessage) error
}

type chatEventProducer interface {
	Produce(ctx context.Context, event *models.ChatMessageEvent) error
}

type ChatService struct {
	chatStorage       chatStorage
	chatEventProducer chatEventProducer
}

func NewChatService(ctx context.Context, chatStorage chatStorage, chatEventProducer chatEventProducer) *ChatService {
	return &ChatService{
		chatStorage:       chatStorage,
		chatEventProducer: chatEventProducer,
	}
}
