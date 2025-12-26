package bootstrap

import (
	"fmt"

	"github.com/mordred-r1/chat-service/config"
	chateventproducer "github.com/mordred-r1/chat-service/internal/producer/chat_event_producer"
)

func InitChatEventProducer(cfg *config.Config) *chateventproducer.ChatEventProducer {
	kafkaBrockers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return chateventproducer.NewChatEventProducer(kafkaBrockers, cfg.Kafka.ChatEventsTopic)
}
