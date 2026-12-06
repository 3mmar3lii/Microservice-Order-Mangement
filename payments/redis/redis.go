package redisclient

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	Addr     string
	Password string
}

func NewClient(ctx context.Context, cfg Config) (*redis.Client, error) {
	if cfg.Addr == "" {
		return nil, fmt.Errorf("Redis address is required")
	}
	if cfg.Password == "" {
		return nil, fmt.Errorf("Redis password is required")
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		if closeErr := client.Close(); closeErr != nil {
			return nil, fmt.Errorf("ping Redis at %s: %w (close client: %v)", cfg.Addr, err, closeErr)
		}
		return nil, fmt.Errorf("ping Redis at %s: %w", cfg.Addr, err)
	}

	return client, nil
}
