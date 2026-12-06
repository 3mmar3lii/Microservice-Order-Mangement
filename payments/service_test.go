package main

import (
	"context"
	"encoding/json"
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

type testOrderInfoStore struct {
	body []byte
	err  error
}

func (s *testOrderInfoStore) SaveOrderInfo(_ context.Context, _ string, body []byte) error {
	s.body = body
	return nil
}

func (s *testOrderInfoStore) GetOrderInfo(context.Context, string) ([]byte, error) {
	return s.body, s.err
}

func orderInfoStoreForTest(t *testing.T) *testOrderInfoStore {
	t.Helper()
	body, err := json.Marshal(Order{
		ID:         "order-123",
		CustomerID: "customer-456",
		Items: []Item{
			{ID: "product-789", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &testOrderInfoStore{body: body}
}

func TestPaymentSucceededPublishesPaidOrder(t *testing.T) {
	publisher := &testOrderPaidPublisher{}
	service := NewPaymentService(nil, publisher, orderInfoStoreForTest(t))

	if err := service.PaymentSucceeded(context.Background(), "order-123"); err != nil {
		t.Fatalf("PaymentSucceeded() error = %v", err)
	}
	if publisher.calls != 1 {
		t.Fatalf("PublishOrderPaid() calls = %d, want 1", publisher.calls)
	}
	if publisher.order.ID != "order-123" || publisher.order.Status != "paid" {
		t.Errorf("published order = %#v, want order ID order-123 with paid status", publisher.order)
	}
	if publisher.order.CustomerID != "customer-456" || len(publisher.order.Items) != 1 ||
		publisher.order.Items[0].ID != "product-789" || publisher.order.Items[0].Quantity != 2 {
		t.Errorf("published order details = %#v, want stored customer and item details", publisher.order)
	}
}

func TestPaymentSucceededReturnsPublisherError(t *testing.T) {
	publishErr := errors.New("publish failed")
	service := NewPaymentService(nil, &testOrderPaidPublisher{err: publishErr}, orderInfoStoreForTest(t))

	if err := service.PaymentSucceeded(context.Background(), "order-123"); !errors.Is(err, publishErr) {
		t.Fatalf("PaymentSucceeded() error = %v, want wrapped publish error", err)
	}
}

func TestPaymentSucceededRejectsBlankOrderID(t *testing.T) {
	publisher := &testOrderPaidPublisher{}
	service := NewPaymentService(nil, publisher, orderInfoStoreForTest(t))

	if err := service.PaymentSucceeded(context.Background(), " "); err == nil {
		t.Fatal("PaymentSucceeded() error = nil, want missing order ID error")
	}
	if publisher.calls != 0 {
		t.Errorf("PublishOrderPaid() calls = %d, want 0", publisher.calls)
	}
}

func TestPaymentSucceededReturnsOrderInfoStoreError(t *testing.T) {
	storeErr := errors.New("Redis unavailable")
	store := &testOrderInfoStore{err: storeErr}
	publisher := &testOrderPaidPublisher{}
	service := NewPaymentService(nil, publisher, store)

	if err := service.PaymentSucceeded(context.Background(), "order-123"); !errors.Is(err, storeErr) {
		t.Fatalf("PaymentSucceeded() error = %v, want wrapped store error", err)
	}
	if publisher.calls != 0 {
		t.Errorf("PublishOrderPaid() calls = %d, want 0", publisher.calls)
	}
}
