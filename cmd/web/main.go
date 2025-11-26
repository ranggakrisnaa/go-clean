package main

import (
	"context"
	"fmt"
	"golang-clean-architecture/internal/config"
	"golang-clean-architecture/internal/delivery/messaging/kafka"
	"golang-clean-architecture/internal/delivery/messaging/rabbitmq"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	_ "golang-clean-architecture/docs"
)

type ServerError struct {
	Service string
	Error   error
	Time    time.Time
}

// @title           Golang Clean Architecture API
// @version         1.0
// @description     RESTful API built with Golang Clean Architecture
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  rangga@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:3000
// @BasePath  /

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)
	producer := config.NewKafkaProducer(viperConfig, log)
	rabbitMQ := config.NewRabbitMQ(viperConfig, log)
	grpcServer := config.NewGRPCServer(viperConfig, log)
	redisClient := config.NewRedis(viperConfig, log)

	config.Bootstrap(&config.BootstrapConfig{
		DB:         db,
		App:        app,
		Log:        log,
		Validate:   validate,
		Config:     viperConfig,
		Producer:   producer,
		RabbitMQ:   rabbitMQ,
		GRPCServer: grpcServer,
		Redis:      redisClient,
	})

	errChan := make(chan ServerError, 5)
	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		webPort := viperConfig.GetInt("web.port")
		log.Infof("Starting Fiber HTTP server on port %d", webPort)

		if err := app.Listen(fmt.Sprintf(":%d", webPort)); err != nil {
			errChan <- ServerError{
				Service: "Fiber HTTP Server",
				Error:   err,
				Time:    time.Now(),
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if viperConfig.GetBool("grpc.enabled") {
			if err := config.StartGRPCServer(grpcServer, viperConfig, log); err != nil {
				errChan <- ServerError{
					Service: "gRPC Server",
					Error:   err,
					Time:    time.Now(),
				}
			}
		}
	}()

	wg.Add(1)
	var kafkaConsumerService *kafka.KafkaConsumerService
	go func() {
		defer wg.Done()
		if producer != nil {
			log.Info("Starting Kafka consumer...")
			consumerGroup := config.NewKafkaConsumerGroup(viperConfig, log)
			kafkaConsumerService = kafka.NewKafkaConsumerService(consumerGroup, log)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if err := kafkaConsumerService.Start(ctx); err != nil {
				errChan <- ServerError{
					Service: "Kafka Consumer",
					Error:   err,
					Time:    time.Now(),
				}
			}
		}
	}()

	wg.Add(1)
	var rabbitMQConsumerService *rabbitmq.RabbitMQConsumerService
	go func() {
		defer wg.Done()
		if rabbitMQ != nil && viperConfig.GetBool("rabbitmq.enabled") {
			log.Info("Starting RabbitMQ consumer...")
			rabbitMQConsumerService = rabbitmq.NewRabbitMQConsumerService(rabbitMQ, log)
			if err := rabbitMQConsumerService.Start(); err != nil {
				errChan <- ServerError{
					Service: "RabbitMQ Consumer",
					Error:   err,
					Time:    time.Now(),
				}
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case err := <-errChan:
			log.Errorf("[%s] Error at %v: %v", err.Service, err.Time, err.Error)
			sigChan <- syscall.SIGTERM
		case sig := <-sigChan:
			log.Infof("Received signal: %v. Starting graceful shutdown...", sig)
		}
	}()

	select {
	case err := <-errChan:
		log.Errorf("[%s] Error at %v: %v", err.Service, err.Time, err.Error)
	case sig := <-sigChan:
		log.Infof("Received signal: %v. Starting graceful shutdown...", sig)
	}

	log.Info("========== GRACEFUL SHUTDOWN IN PROGRESS ==========")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	shutdownWg := sync.WaitGroup{}

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		log.Info("Shutting down Fiber HTTP server...")
		if err := app.ShutdownWithContext(ctx); err != nil {
			log.Errorf("Error shutting down Fiber server: %v", err)
		} else {
			log.Info("Fiber HTTP server shutdown successfully")
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if viperConfig.GetBool("grpc.enabled") {
			log.Info("Shutting down gRPC server...")
			config.StopGRPCServer(grpcServer, log)
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if kafkaConsumerService != nil {
			log.Info("Stopping Kafka consumer...")
			if err := kafkaConsumerService.Stop(); err != nil {
				log.Errorf("Error stopping Kafka consumer: %v", err)
			} else {
				log.Info("Kafka consumer stopped successfully")
			}
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if producer != nil {
			log.Info("Closing Kafka producer...")
			if err := producer.Close(); err != nil {
				log.Errorf("Error closing Kafka producer: %v", err)
			} else {
				log.Info("Kafka producer closed successfully")
			}
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if rabbitMQConsumerService != nil {
			log.Info("Stopping RabbitMQ consumer...")
			if err := rabbitMQConsumerService.Stop(); err != nil {
				log.Errorf("Error stopping RabbitMQ consumer: %v", err)
			} else {
				log.Info("RabbitMQ consumer stopped successfully")
			}
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if rabbitMQ != nil {
			log.Info("Closing RabbitMQ connection...")
			config.CloseRabbitMQ(rabbitMQ, log)
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		log.Info("Closing database connection...")
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				log.Errorf("Error closing database: %v", err)
			} else {
				log.Info("Database connection closed successfully")
			}
		}
	}()

	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if redisClient != nil {
			log.Info("Closing Redis connection...")
			config.CloseRedis(redisClient, log)
		}
	}()

	shutdownWg.Wait()

	log.Info("All services shut down successfully")
	log.Info("========== SHUTDOWN COMPLETE ==========")
}
