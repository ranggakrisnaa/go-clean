package main

import (
	"context"
	"golang-clean-architecture/internal/config"
	"golang-clean-architecture/internal/delivery/messaging"
	"golang-clean-architecture/internal/delivery/messaging/kafka"
	"golang-clean-architecture/internal/delivery/messaging/rabbitmq"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IBM/sarama"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	viperConfig := config.NewViper()
	logger := config.NewLogger(viperConfig)
	logger.Info("Starting unified worker service")

	ctx, cancel := context.WithCancel(context.Background())

	go RunKafkaConsumer(ctx, viperConfig, "users", kafka.NewUserConsumer(logger))

	go RunRabbitConsumer(ctx, viperConfig, logger, "users", rabbitmq.NewUserConsumer(logger))

	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)

	s := <-terminateSignals
	logger.Info("Received stop signal, shutting down gracefully:", s)
	cancel()

	time.Sleep(5 * time.Second)
}

func RunKafkaConsumer(ctx context.Context, cfg *viper.Viper, topic string, consumer messaging.Consumer) {
	consumerGroup := config.NewKafkaConsumerGroup(cfg, nil)
	go kafka.ConsumeTopic(ctx, consumerGroup, topic, nil, func(msg *sarama.ConsumerMessage) error {
		return consumer.Consume(messaging.Message{
			Kafka: msg,
		})
	})
}

func RunRabbitConsumer(ctx context.Context, cfg *viper.Viper, logger *logrus.Logger, queue string, consumer messaging.Consumer) {
	conn := config.NewRabbitMQ(cfg, logger)

	handler := func(msg *amqp.Delivery) error {
		return consumer.Consume(messaging.Message{
			Rabbit: msg,
		})
	}

	groupHandler := rabbitmq.ConsumerGroupHandler{
		QueueName: queue,
		WorkerNum: cfg.GetInt("rabbitmq.workers"),
		Log:       logger,
		Handler:   handler,
	}

	if err := groupHandler.ConsumeQueue(ctx, conn); err != nil {
		logger.WithError(err).Fatal("Failed to start RabbitMQ consumer")
	}
}
