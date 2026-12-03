package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/ammar-alaa/common"
	"github.com/ammar-alaa/common/rabbitmq"
)

type RabbitMQOrderPaidPublisher struct {
	rmq *rabbitmq.RabbitMq
}

func NewRabbitMQOrderPaidPublisher(rmq *rabbitmq.RabbitMq) *RabbitMQOrderPaidPublisher {
	return &RabbitMQOrderPaidPublisher{rmq: rmq}
}

func (p *RabbitMQOrderPaidPublisher) PublishOrderPaid(ctx context.Context, order Order) error {
	if p == nil || p.rmq == nil {
		return errors.New("RabbitMQ is not configured for order-paid events")
	}

	payload, err := common.Marshal(order)
	if err != nil {
		return fmt.Errorf("marshal order-paid event: %w", err)
	}
	if err := rabbitmq.Producer(ctx, payload, rabbitmq.OrderPaidQueue, p.rmq); err != nil {
		return fmt.Errorf("publish order-paid event: %w", err)
	}
	return nil
}
