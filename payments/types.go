package main

import "context"

type PaymentProcessor interface {
	Process(context.Context,Order) error
}



type Item struct {
	ID             string
	Quantity       int32
	Name           string
	CurrencyCode   string
	UnitPriceMinor int64
}

type Order struct {
	ID         string
	CustomerID string
	Status     string
	Items      []Item
}
