package chatcommandconsumer

import (
	"context"

	"github.com/mordred-r1/chat-service/internal/models"
)

type chatCommandProcessor interface {
	Handle(ctx context.Context, chatCommand *models.SendMessageCommand) error
}

type ChatCommandConsumer struct {
	chatCommandProcessor chatCommandProcessor
	kafkaBroker          []string
	topicName            string
}

func NewChatCommandConsumer(chatCommandProcessor chatCommandProcessor, kafkaBroker []string, topicName string) *ChatCommandConsumer {
	return &ChatCommandConsumer{
		chatCommandProcessor: chatCommandProcessor,
		kafkaBroker:          kafkaBroker,
		topicName:            topicName,
	}
}
