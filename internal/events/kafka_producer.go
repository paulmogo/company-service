package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/paulmogo/company-service/internal/domain"
	"github.com/segmentio/kafka-go"
)

// KafkaProducer implements the EventProducer interface
type KafkaProducer struct {
	writer  *kafka.Writer
	enabled bool
}

// NewKafkaProducer creates a new KafkaProducer
func NewKafkaProducer(brokers []string, topic string, enabled bool) *KafkaProducer {
	if !enabled {
		return &KafkaProducer{enabled: false}
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		MaxAttempts:  3,
		BatchTimeout: 10 * time.Millisecond,
		Async:        false, // Synchronous for guaranteed delivery
	}

	return &KafkaProducer{
		writer:  writer,
		enabled: true,
	}
}

// Publish publishes an event to Kafka
func (p *KafkaProducer) Publish(event *domain.CompanyEvent) error {
	if !p.enabled {
		// Silently skip if Kafka is disabled
		return nil
	}

	eventData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(event.CompanyID.String()),
		Value: eventData,
		Time:  event.Timestamp,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	return nil
}

// Close closes the Kafka producer
func (p *KafkaProducer) Close() error {
	if !p.enabled || p.writer == nil {
		return nil
	}

	if err := p.writer.Close(); err != nil {
		return fmt.Errorf("failed to close kafka writer: %w", err)
	}

	return nil
}

// NoOpProducer is a no-op event producer for testing
type NoOpProducer struct{}

// NewNoOpProducer creates a new NoOpProducer
func NewNoOpProducer() *NoOpProducer {
	return &NoOpProducer{}
}

// Publish does nothing
func (p *NoOpProducer) Publish(event *domain.CompanyEvent) error {
	return nil
}

// Close does nothing
func (p *NoOpProducer) Close() error {
	return nil
}
