package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

)

type OrderHandler struct {
	paymentProcessor PaymentProcessor
}

func NewOrderHandler(paymentProcessor PaymentProcessor) *OrderHandler {
	return &OrderHandler{paymentProcessor: paymentProcessor}
}

func (h *OrderHandler) Handle(ctx context.Context, body []byte) error {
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

	paymentUrl, err := h.paymentProcessor.Process(ctx, order);
	if err != nil {
		return fmt.Errorf("process payment for order %q: %w", order.ID, err)
	}

		log.Printf("Created Stripe checkout session for order %s: %s", order.ID,paymentUrl )
	return nil
}
