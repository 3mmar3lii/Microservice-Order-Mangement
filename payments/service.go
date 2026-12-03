package main

import (
	"context"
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
}

func NewPaymentService(service PaymentProcessor, orderPaidPublisher OrderPaidPublisher) *PaymentService {
	return &PaymentService{
		service:            service,
		orderPaidPublisher: orderPaidPublisher,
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

	orderEvent := Order{ID: orderID, Status: "paid"}
	if err := p.orderPaidPublisher.PublishOrderPaid(ctx, orderEvent); err != nil {
		return fmt.Errorf("publish order-paid event for order %q: %w", orderID, err)
	}
	return nil
}
