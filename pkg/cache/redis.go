package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"task-4.1-user-management/internal/config"
)

type RedisClient struct {
	client *redis.Client
	logger *slog.Logger
}

func NewRedisClient(cfg config.RedisConfig, logger *slog.Logger) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Error("Failed to connect to Redis", "addr", cfg.Addr, "error", err)
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Successfully connected to Redis", "addr", cfg.Addr)
	return &RedisClient{
		client: rdb,
		logger: logger,
	}, nil
}

func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	r.logger.Info("Redis GET operation", "key", key)
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			r.logger.Info("Redis cache miss", "key", key)
			return "", nil // Cache miss
		}
		r.logger.Error("Failed to get from Redis", "key", key, "error", err)
		return "", err
	}
	r.logger.Info("Redis cache hit", "key", key, "size", len(result))
	return result, nil
}

func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	var data string
	switch v := value.(type) {
	case string:
		data = v
	default:
		jsonData, err := json.Marshal(value)
		if err != nil {
			r.logger.Error("Failed to marshal data for Redis", "key", key, "error", err)
			return err
		}
		data = string(jsonData)
	}

	r.logger.Info("Redis SET operation", "key", key, "expiration", expiration, "dataSize", len(data))
	err := r.client.Set(ctx, key, data, expiration).Err()
	if err != nil {
		r.logger.Error("Failed to set in Redis", "key", key, "error", err)
		return err
	}
	r.logger.Info("Redis data cached successfully", "key", key, "expiration", expiration, "size", len(data))
	return nil
}

func (r *RedisClient) Delete(ctx context.Context, key string) error {
	result, err := r.client.Del(ctx, key).Result()
	if err != nil {
		r.logger.Error("Failed to delete from Redis", "key", key, "error", err)
		return err
	}
	if result > 0 {
		r.logger.Debug("Cache key deleted", "key", key)
	} else {
		r.logger.Debug("Cache key not found for deletion", "key", key)
	}
	return nil
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}
