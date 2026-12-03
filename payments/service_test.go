package main

import (
	"context"
	"errors"
	"testing"
)

type testOrderPaidPublisher struct {
	order Order
	err   error
	calls int
}

func (p *testOrderPaidPublisher) PublishOrderPaid(_ context.Context, order Order) error {
	p.calls++
	p.order = order
	return p.err
}

func TestPaymentSucceededPublishesPaidOrder(t *testing.T) {
	publisher := &testOrderPaidPublisher{}
	service := NewPaymentService(nil, publisher)

	if err := service.PaymentSucceeded(context.Background(), "order-123"); err != nil {
		t.Fatalf("PaymentSucceeded() error = %v", err)
	}
	if publisher.calls != 1 {
		t.Fatalf("PublishOrderPaid() calls = %d, want 1", publisher.calls)
	}
	if publisher.order.ID != "order-123" || publisher.order.Status != "paid" {
		t.Errorf("published order = %#v, want order ID order-123 with paid status", publisher.order)
	}
}

func TestPaymentSucceededReturnsPublisherError(t *testing.T) {
	publishErr := errors.New("publish failed")
	service := NewPaymentService(nil, &testOrderPaidPublisher{err: publishErr})

	if err := service.PaymentSucceeded(context.Background(), "order-123"); !errors.Is(err, publishErr) {
		t.Fatalf("PaymentSucceeded() error = %v, want wrapped publish error", err)
	}
}

func TestPaymentSucceededRejectsBlankOrderID(t *testing.T) {
	publisher := &testOrderPaidPublisher{}
	service := NewPaymentService(nil, publisher)

	if err := service.PaymentSucceeded(context.Background(), " "); err == nil {
		t.Fatal("PaymentSucceeded() error = nil, want missing order ID error")
	}
	if publisher.calls != 0 {
		t.Errorf("PublishOrderPaid() calls = %d, want 0", publisher.calls)
	}
}
