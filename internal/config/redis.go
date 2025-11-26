package config

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewRedis(config *viper.Viper, log *logrus.Logger) *redis.Client {
	if !config.GetBool("redis.enabled") {
		log.Info("Redis is disabled")
		return nil
	}

	host := config.GetString("redis.host")
	port := config.GetInt("redis.port")
	password := config.GetString("redis.password")
	db := config.GetInt("redis.db")
	maxRetries := config.GetInt("redis.max.retries")
	poolSize := config.GetInt("redis.pool.size")

	client := redis.NewClient(&redis.Options{
		Addr:       fmt.Sprintf("%s:%d", host, port),
		Password:   password,
		DB:         db,
		MaxRetries: maxRetries,
		PoolSize:   poolSize,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Infof("Successfully connected to Redis at %s:%d", host, port)
	return client
}

func CloseRedis(client *redis.Client, log *logrus.Logger) {
	if client == nil {
		return
	}

	if err := client.Close(); err != nil {
		log.Errorf("Failed to close Redis connection: %v", err)
	} else {
		log.Info("Redis connection closed successfully")
	}
}

// GetRedisValue mendapatkan value dari Redis dengan key
func GetRedisValue(ctx context.Context, client *redis.Client, key string, log *logrus.Logger) (string, error) {
	val, err := client.Get(ctx, key).Result()
	if err == redis.Nil {
		log.Debugf("Redis key not found: %s", key)
		return "", nil
	} else if err != nil {
		log.Errorf("Redis get error: %v", err)
		return "", err
	}
	return val, nil
}

// SetRedisValue menyimpan value ke Redis dengan key dan expiration
func SetRedisValue(ctx context.Context, client *redis.Client, key string, value interface{}, expiration time.Duration, log *logrus.Logger) error {
	if err := client.Set(ctx, key, value, expiration).Err(); err != nil {
		log.Errorf("Redis set error: %v", err)
		return err
	}
	return nil
}

// DeleteRedisKey menghapus key dari Redis
func DeleteRedisKey(ctx context.Context, client *redis.Client, key string, log *logrus.Logger) error {
	if err := client.Del(ctx, key).Err(); err != nil {
		log.Errorf("Redis delete error: %v", err)
		return err
	}
	return nil
}
