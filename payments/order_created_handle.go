package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type StripeOrderCreatedHandler struct {
	paymentProcessor PaymentProcessor
}

func NewStripeOrderCreatedHandler(paymentProcessor PaymentProcessor) *StripeOrderCreatedHandler {
	return &StripeOrderCreatedHandler{paymentProcessor: paymentProcessor}
}

func (h *StripeOrderCreatedHandler) Handle(ctx context.Context, body []byte) error {
	if h == nil || h.paymentProcessor == nil {
		return fmt.Errorf("payment processor is not configured")
	}

	var order Order

	if err := json.Unmarshal(body, &order); err != nil {
		return fmt.Errorf("decode order-created event: %w", err)
	}

	if strings.TrimSpace(order.ID) == "" {
		return fmt.Errorf("order-created event has no order ID")
	}

	if err := h.paymentProcessor.Process(ctx, order); err != nil {
		return fmt.Errorf("process payment for order %q: %w", order.ID, err)
	}
	return nil
}
