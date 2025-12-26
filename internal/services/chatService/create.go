package chatservice

import (
	"context"

	"github.com/mordred-r1/chat-service/internal/models"
)

// Create stores a new chat message and publishes a ChatMessageEvent.
func (s *ChatService) Create(ctx context.Context, msg *models.ChatMessage) error {
	if err := s.chatStorage.Create(ctx, msg); err != nil {
		return err
	}

	event := &models.ChatMessageEvent{
		ID:      msg.ID,
		Content: msg.Content,
		Sender:  msg.Sender,
		ToRoom:  msg.ToRoom,
	}

	if err := s.chatEventProducer.Produce(ctx, event); err != nil {
		return err
	}

	return nil
}
