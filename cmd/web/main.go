package main

import (
	"context"
	"fmt"
	"golang-clean-architecture/internal/config"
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

// @title Golang Clean Architecture API
// @version 1.0
// @description RESTful API built with Golang Clean Architecture
// @host localhost:3000
// @BasePath /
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
		GRPCServer: grpcServer,
		Redis:      redisClient,
	})

	errChan := make(chan ServerError, 5)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// ==== CONTEXT UNTUK SHUTDOWN ====
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var shutdownErr bool
	var wg sync.WaitGroup

	// ==== START FIBER HTTP SERVER ====
	wg.Add(1)
	go func() {
		defer wg.Done()
		webPort := viperConfig.GetInt("web.port")
		log.Infof("Starting Fiber HTTP server on port %d", webPort)
		if err := app.Listen(fmt.Sprintf(":%d", webPort)); err != nil {
			errChan <- ServerError{"Fiber HTTP Server", err, time.Now()}
		}
	}()

	// ==== START gRPC SERVER ====
	wg.Add(1)
	go func() {
		defer wg.Done()
		if viperConfig.GetBool("grpc.enabled") {
			if err := config.StartGRPCServer(grpcServer, viperConfig, log); err != nil {
				errChan <- ServerError{"gRPC Server", err, time.Now()}
			}
		}
	}()

	// ==== LISTEN SIGNAL OR ERROR ====
	go func() {
		select {
		case err := <-errChan:
			log.Errorf("[%s] Error at %v: %v", err.Service, err.Time, err.Error)
			cancel() // trigger shutdown
		case sig := <-sigChan:
			log.Infof("Received signal: %v. Starting graceful shutdown...", sig)
			cancel()
		}
	}()

	// ==== WAIT UNTIL CONTEXT CANCELED ====
	<-ctx.Done()
	log.Info("========== GRACEFUL SHUTDOWN IN PROGRESS ==========")

	// ==== SHUTDOWN SERVICES ====
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	var shutdownWg sync.WaitGroup

	// Fiber
	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		log.Info("Shutting down Fiber HTTP server...")
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			log.Errorf("Error shutting down Fiber server: %v", err)
			shutdownErr = true
		} else {
			log.Info("Fiber HTTP server shutdown successfully")
		}
	}()

	// gRPC
	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if viperConfig.GetBool("grpc.enabled") {
			log.Info("Shutting down gRPC server...")
			config.StopGRPCServer(grpcServer, log)
		}
	}()

	// RabbitMQ
	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		if rabbitMQ != nil {
			log.Info("Closing RabbitMQ connection...")
			config.CloseRabbitMQ(rabbitMQ, log)
		}
	}()

	// Database
	shutdownWg.Add(1)
	go func() {
		defer shutdownWg.Done()
		log.Info("Closing database connection...")
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				log.Errorf("Error closing database: %v", err)
				shutdownErr = true
			} else {
				log.Info("Database connection closed successfully")
			}
		}
	}()

	// Redis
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

	if shutdownErr {
		os.Exit(1)
	} else {
		os.Exit(0)
	}
}
