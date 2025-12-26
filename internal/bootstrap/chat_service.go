package bootstrap

import (
	"context"

	"github.com/mordred-r1/chat-service/config"
	chateventproducer "github.com/mordred-r1/chat-service/internal/producer/chat_event_producer"
	chatservice "github.com/mordred-r1/chat-service/internal/services/chatService"
	"github.com/mordred-r1/chat-service/internal/storage/pgstorage"
)

func InitChatService(storage *pgstorage.PGstorage, cfg *config.Config, chatEventProducer *chateventproducer.ChatEventProducer) *chatservice.ChatService {
	return chatservice.NewChatService(context.Background(), storage, chatEventProducer)
}
