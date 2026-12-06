package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type OrderPaidPublisher interface {
	PublishOrderPaid(context.Context, Order) error
}

type PaymentService struct {
	service            PaymentProcessor
	orderPaidPublisher OrderPaidPublisher
	orderInfoStore     OrderInfoStore
}

func NewPaymentService(service PaymentProcessor, orderPaidPublisher OrderPaidPublisher, orderInfoStore OrderInfoStore) *PaymentService {
	return &PaymentService{
		service:            service,
		orderPaidPublisher: orderPaidPublisher,
		orderInfoStore:     orderInfoStore,
	}
}

func (p *PaymentService) Process(ctx context.Context, order Order) (string, error) {
	if p == nil || p.service == nil {
		return "", errors.New("payment processor is not configured")
	}
	return p.service.Process(ctx, order)
}

func (p *PaymentService) PaymentSucceeded(ctx context.Context, orderID string) error {
	if p == nil {
		return errors.New("payment service is not configured")
	}
	if strings.TrimSpace(orderID) == "" {
		return errors.New("order ID is required")
	}
	if p.orderPaidPublisher == nil {
		return errors.New("order-paid publisher is not configured")
	}
	if p.orderInfoStore == nil {
		return errors.New("order info store is not configured")
	}

	body, err := p.orderInfoStore.GetOrderInfo(ctx, orderID)
	if err != nil {
		return fmt.Errorf("load order %q for paid event: %w", orderID, err)
	}

	var orderEvent Order
	if err := json.Unmarshal(body, &orderEvent); err != nil {
		return fmt.Errorf("decode stored order %q: %w", orderID, err)
	}
	if orderEvent.ID != orderID {
		return fmt.Errorf("stored order ID %q does not match requested order %q", orderEvent.ID, orderID)
	}
	orderEvent.Status = "paid"

	if err := p.orderPaidPublisher.PublishOrderPaid(ctx, orderEvent); err != nil {
		return fmt.Errorf("publish order-paid event for order %q: %w", orderID, err)
	}
	return nil
}
