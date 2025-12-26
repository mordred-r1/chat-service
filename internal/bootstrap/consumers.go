package bootstrap

import (
	"fmt"

	"github.com/mordred-r1/chat-service/config"
	chatcommandconsumer "github.com/mordred-r1/chat-service/internal/consumer/chat_command_consumer"
	chatcommandprocessor "github.com/mordred-r1/chat-service/internal/services/processors/chat_command_processor"
)

func InitChatCommandConsumer(cfg *config.Config, chatCommandProcessor *chatcommandprocessor.ChatCommandProcessor) *chatcommandconsumer.ChatCommandConsumer {
	kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return chatcommandconsumer.NewChatCommandConsumer(chatCommandProcessor, kafkaBrokers, cfg.Kafka.ChatCommandTopic)
}
