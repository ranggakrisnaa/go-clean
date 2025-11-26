package rabbitmq

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/streadway/amqp"
)

// RabbitMQConsumerService mengelola RabbitMQ consumer untuk semua queues
type RabbitMQConsumerService struct {
	Connection *amqp.Connection
	Log        *logrus.Logger
	queues     map[string]*amqp.Channel
	stopChan   chan struct{}
}

// NewRabbitMQConsumerService membuat instance baru dari RabbitMQConsumerService
func NewRabbitMQConsumerService(
	conn *amqp.Connection,
	log *logrus.Logger,
) *RabbitMQConsumerService {
	return &RabbitMQConsumerService{
		Connection: conn,
		Log:        log,
		queues:     make(map[string]*amqp.Channel),
		stopChan:   make(chan struct{}),
	}
}

// Start memulai konsumsi dari semua queues
func (s *RabbitMQConsumerService) Start() error {
	s.Log.Info("Starting RabbitMQ consumer service...")

	queueConfigs := []struct {
		name        string
		durable     bool
		exchangeKey string
	}{
		{"user_queue", true, "user_exchange"},
		{"contact_queue", true, "contact_exchange"},
		{"address_queue", true, "address_exchange"},
	}

	for _, qConfig := range queueConfigs {
		if err := s.startQueueConsumer(qConfig.name, qConfig.durable, qConfig.exchangeKey); err != nil {
			s.Log.WithError(err).Errorf("Failed to start consumer for queue: %s", qConfig.name)
			return err
		}
	}

	return nil
}

// startQueueConsumer memulai consumer untuk queue tertentu
func (s *RabbitMQConsumerService) startQueueConsumer(queueName string, durable bool, exchangeKey string) error {
	ch, err := s.Connection.Channel()
	if err != nil {
		s.Log.WithError(err).Error("Failed to open channel")
		return err
	}

	// Declare queue
	_, err = ch.QueueDeclare(
		queueName, // name
		durable,   // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		s.Log.WithError(err).Errorf("Failed to declare queue: %s", queueName)
		ch.Close()
		return err
	}

	// Set QoS
	if err := ch.Qos(10, 0, false); err != nil {
		s.Log.WithError(err).Error("Failed to set QoS")
		ch.Close()
		return err
	}

	// Consume messages
	msgs, err := ch.Consume(
		queueName, // queue
		"",        // consumer
		false,     // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
	if err != nil {
		s.Log.WithError(err).Errorf("Failed to register consumer for queue: %s", queueName)
		ch.Close()
		return err
	}

	s.queues[queueName] = ch

	// Process messages in a goroutine
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.Log.Errorf("Panic in queue consumer for %s: %v", queueName, r)
			}
			ch.Close()
		}()

		s.Log.Infof("RabbitMQ consumer started for queue: %s", queueName)

		for {
			select {
			case <-s.stopChan:
				s.Log.Infof("Stopping consumer for queue: %s", queueName)
				return
			case msg, ok := <-msgs:
				if !ok {
					s.Log.Infof("Message channel closed for queue: %s", queueName)
					return
				}

				// Process message based on queue type
				if err := s.processMessage(queueName, msg.Body); err != nil {
					s.Log.WithError(err).Errorf("Error processing message from queue: %s", queueName)
					msg.Nack(false, true) // Nack and requeue
				} else {
					msg.Ack(false) // Acknowledge
				}
			}
		}
	}()

	return nil
}

// processMessage memproses message berdasarkan tipe queue
func (s *RabbitMQConsumerService) processMessage(queueName string, body []byte) error {
	switch queueName {
	case "user_queue":
		var userEvent map[string]interface{}
		if err := json.Unmarshal(body, &userEvent); err != nil {
			return err
		}
		s.Log.Infof("Processing user message from RabbitMQ: %v", userEvent)
		return nil

	case "contact_queue":
		var contactEvent map[string]interface{}
		if err := json.Unmarshal(body, &contactEvent); err != nil {
			return err
		}
		s.Log.Infof("Processing contact message from RabbitMQ: %v", contactEvent)
		return nil

	case "address_queue":
		var addressEvent map[string]interface{}
		if err := json.Unmarshal(body, &addressEvent); err != nil {
			return err
		}
		s.Log.Infof("Processing address message from RabbitMQ: %v", addressEvent)
		return nil

	default:
		return fmt.Errorf("unknown queue type: %s", queueName)
	}
}

// Stop menghentikan RabbitMQ consumer
func (s *RabbitMQConsumerService) Stop() error {
	s.Log.Info("Stopping RabbitMQ consumer service...")
	close(s.stopChan)

	// Give some time for goroutines to finish
	time.Sleep(1 * time.Second)

	// Close all channels
	for queueName, ch := range s.queues {
		if err := ch.Close(); err != nil {
			s.Log.WithError(err).Warnf("Error closing channel for queue: %s", queueName)
		}
	}

	return nil
}
