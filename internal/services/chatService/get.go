package chatservice

import (
	"context"

	"github.com/mordred-r1/chat-service/internal/models"
)

// Get retrieves a chat message by id.
func (s *ChatService) Get(ctx context.Context, id string) (*models.ChatMessage, error) {
	return s.chatStorage.Get(ctx, id)
}
