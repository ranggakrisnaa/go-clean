package kafka

import (
	"context"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

// KafkaConsumerService mengelola Kafka consumer untuk semua topics
type KafkaConsumerService struct {
	ConsumerGroup   sarama.ConsumerGroup
	Log             *logrus.Logger
	userConsumer    *UserConsumer
	contactConsumer *ContactConsumer
	addressConsumer *AddressConsumer
}

// NewKafkaConsumerService membuat instance baru dari KafkaConsumerService
func NewKafkaConsumerService(
	consumerGroup sarama.ConsumerGroup,
	log *logrus.Logger,
) *KafkaConsumerService {
	return &KafkaConsumerService{
		ConsumerGroup:   consumerGroup,
		Log:             log,
		userConsumer:    NewUserConsumer(log),
		contactConsumer: NewContactConsumer(log),
		addressConsumer: NewAddressConsumer(log),
	}
}

// Start memulai konsumsi dari semua topics
func (s *KafkaConsumerService) Start(ctx context.Context) error {
	s.Log.Info("Starting Kafka consumer service...")

	// Consume user messages
	ConsumeTopic(ctx, s.ConsumerGroup, "users", s.Log, func(message *sarama.ConsumerMessage) error {
		return s.userConsumer.Consume(message)
	})

	// Consume contact messages
	ConsumeTopic(ctx, s.ConsumerGroup, "contacts", s.Log, func(message *sarama.ConsumerMessage) error {
		return s.contactConsumer.Consume(message)
	})

	// Consume address messages
	ConsumeTopic(ctx, s.ConsumerGroup, "addresses", s.Log, func(message *sarama.ConsumerMessage) error {
		return s.addressConsumer.Consume(message)
	})

	// Handle consumer group errors in separate goroutine
	go func() {
		for err := range s.ConsumerGroup.Errors() {
			s.Log.WithError(err).Error("Kafka consumer group error")
		}
	}()

	return nil
}

// Stop menghentikan Kafka consumer
func (s *KafkaConsumerService) Stop() error {
	s.Log.Info("Stopping Kafka consumer service...")
	if s.ConsumerGroup != nil {
		if err := s.ConsumerGroup.Close(); err != nil {
			s.Log.WithError(err).Error("Error closing consumer group")
			return err
		}
		s.Log.Info("Kafka consumer group closed successfully")
	}
	return nil
}
