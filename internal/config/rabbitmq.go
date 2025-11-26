package config

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/streadway/amqp"
)

func NewRabbitMQ(config *viper.Viper, log *logrus.Logger) *amqp.Connection {
	if !config.GetBool("rabbitmq.enabled") {
		log.Info("RabbitMQ is disabled")
		return nil
	}

	user := config.GetString("rabbitmq.user")
	password := config.GetString("rabbitmq.password")
	host := config.GetString("rabbitmq.host")
	port := config.GetInt("rabbitmq.port")

	url := fmt.Sprintf("amqp://%s:%s@%s:%d/", user, password, host, port)

	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	log.Infof("Successfully connected to RabbitMQ at %s:%d", host, port)
	return conn
}

func NewRabbitMQChannel(conn *amqp.Connection, log *logrus.Logger) *amqp.Channel {
	if conn == nil {
		log.Warn("RabbitMQ connection is nil, returning nil channel")
		return nil
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open RabbitMQ channel: %v", err)
	}

	return ch
}

func CloseRabbitMQ(conn *amqp.Connection, log *logrus.Logger) {
	if conn == nil {
		return
	}

	err := conn.Close()
	if err != nil {
		log.Errorf("Failed to close RabbitMQ connection: %v", err)
	} else {
		log.Info("RabbitMQ connection closed")
	}
}
