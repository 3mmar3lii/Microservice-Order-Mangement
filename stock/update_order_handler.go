package main

import (
	"context"
	"encoding/json"
	"fmt"
)

type UpdateOrderHandler struct {
	store StockStore
}

func NewUpdateOrderHandler(store StockStore) *UpdateOrderHandler {
	return &UpdateOrderHandler{
		store,
	}
}

func (o *UpdateOrderHandler) Handle(ctx context.Context, body []byte) error {
	if o == nil || o.store == nil {
		return fmt.Errorf("stock  store  is not configured")
	}
	var orderStock Order

	if err := json.Unmarshal(body, &orderStock); err != nil {
		return fmt.Errorf("decode order-created event: %w", err)
	}

	if err := o.store.UpdateOrderInStockStore(ctx, orderStock); err != nil {
		return fmt.Errorf("update stock for paid order %q: %w", orderStock.ID, err)
	}

	return nil
}
