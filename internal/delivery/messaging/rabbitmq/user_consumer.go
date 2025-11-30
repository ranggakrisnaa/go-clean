package rabbitmq

import (
	"fmt"
	"golang-clean-architecture/internal/delivery/messaging"

	"github.com/sirupsen/logrus"
)

type UserConsumer struct {
	Log *logrus.Logger
}

func NewUserConsumer(log *logrus.Logger) *UserConsumer {
	return &UserConsumer{Log: log}
}

func (c *UserConsumer) Consume(msg messaging.Message) error {
	if msg.Source != "rabbitmq" || msg.Rabbit == nil {
		return fmt.Errorf("invalid RabbitMQ message")
	}

	c.Log.Infof("Received RabbitMQ message: %s from queue %s",
		string(msg.Rabbit.Body), msg.Rabbit.RoutingKey)
	return nil
}
