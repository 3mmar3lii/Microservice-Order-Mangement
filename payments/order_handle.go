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
	orderInfoStore   OrderInfoStore
}

func NewOrderHandler(paymentProcessor PaymentProcessor, orderInfoStore OrderInfoStore) *OrderHandler {
	return &OrderHandler{paymentProcessor: paymentProcessor,
		orderInfoStore: orderInfoStore,
	}
}

func (h *OrderHandler) Handle(ctx context.Context, body []byte) error {
	if h == nil || h.paymentProcessor == nil {
		return fmt.Errorf("payment processor is not configured")
	}
	if h.orderInfoStore == nil {
		return fmt.Errorf("order info store is not configured")
	}

	var order Order

	if err := json.Unmarshal(body, &order); err != nil {
		return fmt.Errorf("decode order-created event: %w", err)
	}

	if strings.TrimSpace(order.ID) == "" {
		return fmt.Errorf("order-created event has no order ID")
	}

	// Store the order in redis before process it
	if err := h.orderInfoStore.SaveOrderInfo(ctx, order.ID, body); err != nil {
		return fmt.Errorf("save order %q before processing payment: %w", order.ID, err)
	}

	paymentUrl, err := h.paymentProcessor.Process(ctx, order)
	if err != nil {
		return fmt.Errorf("process payment for order %q: %w", order.ID, err)
	}

	log.Printf("Created Stripe checkout session for order %s: %s", order.ID, paymentUrl)
	return nil
}
