package main

import (
	"context"
	pb "github.com/ammar-alaa/common/api"
)

type Item struct {
	ID             string
	Quantity       int32
	Name           string
	CurrencyCode   string
	UnitPriceMinor int64
}

type CreateOrderRequest struct {
	CustomerID string
	Items      []Item
}

type Order struct {
	ID         string
	CustomerID string
	Status     string
	Items      []Item
}

// Store Interface for Service layer - Bussiness
type OrderService interface {
	CreateOrder(context.Context, CreateOrderRequest) (Order, error)
	UpdateOrderStatus(context.Context, *pb.UpdateOrderStatusRequest) (*pb.UpdateOrderStatusResponse, error)
}

// Store Interface for DB
type OrderStore interface {
	Create(context.Context, CreateOrderRequest) (Order, error)
	UpdateOrderStatus(context.Context, string) error
}
