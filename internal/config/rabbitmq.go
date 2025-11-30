package config

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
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
