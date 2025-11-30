package kafka

import (
	"encoding/json"
	"fmt"
	"golang-clean-architecture/internal/delivery/messaging"
	"golang-clean-architecture/internal/model"

	"github.com/sirupsen/logrus"
)

type UserConsumer struct {
	Log *logrus.Logger
}

func NewUserConsumer(log *logrus.Logger) *UserConsumer {
	return &UserConsumer{Log: log}
}

func (c *UserConsumer) Consume(msg messaging.Message) error {
	if msg.Source != "kafka" || msg.Kafka == nil {
		return fmt.Errorf("invalid Kafka message")
	}

	event := new(model.UserEvent)
	if err := json.Unmarshal(msg.Kafka.Value, event); err != nil {
		c.Log.WithError(err).Error("error unmarshalling User event")
		return err
	}

	c.Log.Infof("Received user event: %v from topic %s partition %d offset %d",
		event, msg.Kafka.Topic, msg.Kafka.Partition, msg.Kafka.Offset)
	return nil
}
