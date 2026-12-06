package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	pb "github.com/ammar-alaa/common/api"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStockStore struct {
	db          *pgxpool.Pool
	orderClient pb.OrderServiceClient
}

func NewPostgresStore(db *pgxpool.Pool, orderClient pb.OrderServiceClient) *PostgresStockStore {
	return &PostgresStockStore{db: db,
		orderClient: orderClient,
	}
}

func (s *PostgresStockStore) CheckOrderInStockStore(ctx context.Context, items StockOrderRequest) (*StockOrderResponse, error) {
	log.Printf("Checking in the stock store ..... %v", items)

	emptyStockResponse := &StockOrderResponse{
		IsAvailable: false,
		Items:       make([]StockOrderItem, 0),
	}

	if len(items.Items) == 0 {
		return emptyStockResponse, errors.New("order has no items to check")
	}

	productIDs := make([]string, 0, len(items.Items))
	requestedQuantityByID := make(map[string]int64, len(items.Items))
	for _, item := range items.Items {
		if item.Quantity <= 0 {
			return emptyStockResponse, fmt.Errorf("invalid quantity for product %s", item.ID)
		}
		productIDs = append(productIDs, item.ID)
		requestedQuantityByID[item.ID] += int64(item.Quantity)
	}

	query := `SELECT id, name, quantity, unit_price_minor, currency_code
	FROM public.products
	WHERE id = ANY($1);`

	rows, err := s.db.Query(ctx, query, productIDs)
	if err != nil {
		return emptyStockResponse, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	productsByID := make(map[string]StockOrderItem, len(productIDs))
	for rows.Next() {
		var product StockOrderItem
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Quantity,
			&product.UnitPriceMinor,
			&product.CurrencyCode,
		); err != nil {
			return emptyStockResponse, fmt.Errorf("scan product row: %w", err)
		}
		productsByID[product.ID] = product
	}

	if err := rows.Err(); err != nil {
		return emptyStockResponse, fmt.Errorf("iterate product rows: %w", err)
	}

	responseItems := make([]StockOrderItem, 0, len(items.Items))
	for _, item := range items.Items {
		product, exists := productsByID[item.ID]
		if !exists || int64(product.Quantity) < requestedQuantityByID[item.ID] {
			return emptyStockResponse, nil
		}
		product.Quantity = item.Quantity
		responseItems = append(responseItems, product)
	}
	return &StockOrderResponse{
		IsAvailable: true,
		Items:       responseItems,
	}, nil
}

func (s *PostgresStockStore) UpdateOrderInStockStore(ctx context.Context, order Order) error {
	log.Printf("Updating stock for order %v", order)

	if err := validateOrder(order); err != nil {
		return err
	}

	if s.orderClient == nil {
		return errors.New("order service client is not configured")
	}

	query := `UPDATE public.products
	SET quantity = quantity - $1
	WHERE id = $2
	  AND quantity >= $1;`

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin stock update for order %q: %w", order.ID, err)
	}
	defer tx.Rollback(ctx)

	for _, item := range order.Items {
		result, err := tx.Exec(ctx, query, item.Quantity, item.ID)
		if err != nil {
			return fmt.Errorf("update stock for product %q in order %q: %w", item.ID, order.ID, err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("could not update stock for product %q in order %q: product not found or insufficient stock", item.ID, order.ID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit stock update for order %q: %w", order.ID, err)
	}

	response, err := s.orderClient.UpdateOrderStatus(ctx, &pb.UpdateOrderStatusRequest{
		OrderIdToUpdate: order.ID,
	})
	if err != nil {
		return fmt.Errorf("update order %q status: %w", order.ID, err)
	}
	if response == nil || response.GetStatus() != "paid" {
		status := ""
		if response != nil {
			status = response.GetStatus()
		}
		return fmt.Errorf("order %q status is %q, want %q", order.ID, status, "paid")
	}
	return nil
}

func validateOrder(order Order) error {

	if strings.TrimSpace(order.ID) == "" {
		return errors.New("no order id to update")
	}
	if len(order.Items) == 0 {
		return errors.New("order has no items to update")
	}

	for _, item := range order.Items {
		if strings.TrimSpace(item.ID) == "" {
			return errors.New("order contains an item with no product id")
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("invalid quantity for product %q", item.ID)
		}
	}

	return nil
}
