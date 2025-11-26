package config

import (
	"fmt"
	"net"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
)

func NewGRPCServer(config *viper.Viper, log *logrus.Logger) *grpc.Server {
	opts := []grpc.ServerOption{
		grpc.MaxConcurrentStreams(config.GetUint32("grpc.max.concurrent.streams")),
		grpc.ConnectionTimeout(config.GetDuration("grpc.connection.timeout")),
	}

	server := grpc.NewServer(opts...)
	log.Info("gRPC server created successfully")

	return server
}

func StartGRPCServer(server *grpc.Server, config *viper.Viper, log *logrus.Logger) error {
	if !config.GetBool("grpc.enabled") {
		log.Info("gRPC is disabled")
		return nil
	}

	port := config.GetInt("grpc.port")
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Errorf("Failed to listen on port %d: %v", port, err)
		return err
	}

	log.Infof("Starting gRPC server on port %d", port)

	go func() {
		if err := server.Serve(listener); err != nil {
			log.Errorf("gRPC server error: %v", err)
		}
	}()

	return nil
}

func StopGRPCServer(server *grpc.Server, log *logrus.Logger) {
	if server == nil {
		return
	}

	server.GracefulStop()
	log.Info("gRPC server stopped gracefully")
}
