package chateventproducer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/mordred-r1/chat-service/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

type ChatEventProducer struct {
	writer *kafka.Writer
	topic  string
}

func NewChatEventProducer(brokers []string, topic string) *ChatEventProducer {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.Hash{},
		// reasonable defaults
		Async: false,
	}
	return &ChatEventProducer{writer: w, topic: topic}
}

// Produce sends the ChatEvent to Kafka as a JSON-encoded message. The event Name is used as the message key.
func (p *ChatEventProducer) Produce(ctx context.Context, event *models.ChatMessageEvent) error {
	if event == nil {
		return errors.New("event is nil")
	}
	b, err := json.Marshal(event)
	if err != nil {
		return errors.Wrap(err, "marshal event")
	}

	msg := kafka.Message{
		Key:   []byte(event.ID),
		Value: b,
		Time:  time.Now(),
	}

	// WriteMessage is blocking and returns when message is accepted by broker
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return errors.Wrap(err, "write message to kafka")
	}
	return nil
}

// Close closes the underlying writer.
func (p *ChatEventProducer) Close(ctx context.Context) error {
	if p.writer == nil {
		return nil
	}
	return p.writer.Close()
}
