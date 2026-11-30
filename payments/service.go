package main

import (
	"context"
	"errors"
)

type PaymentService struct {
	service PaymentProcessor
}

func NewPaymentService(service PaymentProcessor) *PaymentService {
	return &PaymentService{service: service}
}

func (p *PaymentService) Process(ctx context.Context, order Order) error {
	if p == nil || p.service == nil {
		return errors.New("payment processor is not configured")
	}
	return p.service.Process(ctx, order)
}
