package chatcommandprocessor

import (
	"context"

	"github.com/google/uuid"
	"github.com/mordred-r1/chat-service/internal/models"
)

func (p *ChatCommandProcessor) Handle(ctx context.Context, cmd *models.SendMessageCommand) error {
	message := &models.ChatMessage{
		ID:      uuid.New().String(),
		Content: cmd.Content,
		Sender:  cmd.Sender,
		ToRoom:  cmd.ToRoom,
	}
	return p.chatService.Create(ctx, message)
}
