package bootstrap

import (
	"context"

	chatcommandconsumer "github.com/mordred-r1/chat-service/internal/consumer/chat_command_consumer"
)

func AppRun(chatCommandConsumer *chatcommandconsumer.ChatCommandConsumer) {
	chatCommandConsumer.Consume(context.Background())
}
