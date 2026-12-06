package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type OrderInfoStore interface {
	SaveOrderInfo(context.Context, string, []byte) error
	GetOrderInfo(context.Context, string) ([]byte, error)
}

type RedisOrderInfoStore struct {
	client *redis.Client
}

const orderSnapshotTTL = 7 * 24 * time.Hour

func NewRedisOrderInfoStore(client *redis.Client) (*RedisOrderInfoStore, error) {
	if client == nil {
		return nil, errors.New("Redis client is not configured")
	}
	return &RedisOrderInfoStore{client: client}, nil
}

func (s *RedisOrderInfoStore) SaveOrderInfo(ctx context.Context, orderID string, body []byte) error {
	if s == nil || s.client == nil {
		return errors.New("order info store is not configured")
	}
	if strings.TrimSpace(orderID) == "" {
		return errors.New("order ID is required")
	}
	if len(body) == 0 {
		return fmt.Errorf("order %q has an empty snapshot", orderID)
	}

	key := "payment:order:" + orderID
	if err := s.client.Set(ctx, key, body, orderSnapshotTTL).Err(); err != nil {
		return fmt.Errorf("store order %q in Redis: %w", orderID, err)
	}
	return nil
}

func (s *RedisOrderInfoStore) GetOrderInfo(ctx context.Context, orderID string) ([]byte, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("order info store is not configured")
	}
	if strings.TrimSpace(orderID) == "" {
		return nil, errors.New("order ID is required")
	}

	key := "payment:order:" + orderID
	body, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("order %q was not found in Redis: %w", orderID, err)
	}
	if err != nil {
		return nil, fmt.Errorf("get order %q from Redis: %w", orderID, err)
	}
	return body, nil
}
