package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	pb "github.com/ammar-alaa/common/api"
	rabbitmq "github.com/ammar-alaa/common/rabbitmq"
)

type service struct {
	store       OrderStore
	stockClient pb.StockServiceClient
	rabbitMq    *rabbitmq.RabbitMq
}

func NewService(store OrderStore, stockClient pb.StockServiceClient, rabbitMq *rabbitmq.RabbitMq) *service {
	return &service{store: store, stockClient: stockClient, rabbitMq: rabbitMq}
}

func (s *service) CreateOrder(ctx context.Context, OrderRequest CreateOrderRequest) (Order, error) {

	var stockItems []*pb.ItemsWithQuantity
	for _, item := range OrderRequest.Items {
		stockItems = append(stockItems, &pb.ItemsWithQuantity{
			ID:       item.ID,
			Quantity: item.Quantity,
		})
	}

	res, err := s.stockClient.CheckOrderInStock(ctx, &pb.CheckIfItemIsInStockRequest{
		Items: stockItems,
	})
	if err != nil {
		return Order{}, err
	}

	if res == nil {
		return Order{}, errors.New("stock service returned an empty response")
	}

	if !res.IsAvailable {
		return Order{}, errors.New("one or more items are unavailable")
	}

	if len(res.Items) != len(OrderRequest.Items) {
		return Order{}, errors.New("stock service returned an unexpected number of items")
	}

	OrderRequest.Items = make([]Item, 0, len(res.Items))
	for _, item := range res.Items {
		if item == nil {
			return Order{}, errors.New("stock service returned an empty item")
		}

		OrderRequest.Items = append(OrderRequest.Items, Item{
			ID:             item.ID,
			Quantity:       item.Quantity,
			Name:           item.Name,
			UnitPriceMinor: item.UnitPriceMinor,
			CurrencyCode:   item.CurrencyCode,
		})
	}

	order, err := s.store.Create(ctx, OrderRequest)
	if err != nil {
		return Order{}, fmt.Errorf("create order: %w", err)
	}

	// 10req/s -> 10 routines ->
	go func(o Order) {
		pubCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.publishOrderCreated(pubCtx, rabbitmq.OrderCreatedQueue, o); err != nil {
			log.Printf("ERROR: failed to publish order created event (order_id=%s): %v", o.ID, err)
		}
	}(order)

	return order, nil
}

func (s *service) publishOrderCreated(ctx context.Context, queueName string, orderCrEvent Order) error {

	payload, marshalErr := json.Marshal(orderCrEvent)
	if marshalErr != nil {
		return fmt.Errorf("marshal order event: %w", marshalErr)
	}

	err := rabbitmq.Producer(ctx, payload, queueName, s.rabbitMq)
	if err != nil {
		return err
	}
	return nil
}

func (s *service) UpdateOrderStatus(ctx context.Context, request *pb.UpdateOrderStatusRequest) (*pb.UpdateOrderStatusResponse, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("order store is not configured")
	}
	if request == nil {
		return nil, errors.New("order status request is required")
	}

	orderID := strings.TrimSpace(request.OrderIdToUpdate)
	if orderID == "" {
		return nil, errors.New("order ID is required")
	}

	 err := s.store.UpdateOrderStatus(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("update status for order %q: %w", orderID, err)
	}

	return &pb.UpdateOrderStatusResponse{Status: "paid"}, nil
}
