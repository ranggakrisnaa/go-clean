package messaging

import (
	"github.com/IBM/sarama"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Message struct {
	Source string
	Kafka  *sarama.ConsumerMessage
	Rabbit *amqp.Delivery
}

type Consumer interface {
	Consume(msg Message) error
}
