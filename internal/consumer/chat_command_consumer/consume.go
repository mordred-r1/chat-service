package chatcommandconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/mordred-r1/chat-service/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *ChatCommandConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "ChatCommandConsumer_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("ChatCommandConsumer.consume error", "error", err.Error())
		} else {
			fmt.Println("Received message:", string(msg.Value))
		}
		var chatCommand *models.SendMessageCommand
		err = json.Unmarshal(msg.Value, &chatCommand)
		if err != nil {
			slog.Error("parce", "error", err)
			continue
		}
		err = c.chatCommandProcessor.Handle(ctx, chatCommand)
		if err != nil {
			slog.Error("Handle", "error", err)
		}
	}

}
