package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/ammar-alaa/common"
	stripe "github.com/stripe/stripe-go/v87"
)

var (
	STRIPE_SECRET_KEY = common.EnvString("STRIPE_SECRET_KEY", "")
)

// Stripe code logic here
type Stripe struct {
	client *stripe.Client
}

func NewStripe() *Stripe {
	return &Stripe{
		client: stripe.NewClient(STRIPE_SECRET_KEY),
	}
}

func (s *Stripe) Process(ctx context.Context, order Order) (string, error) {
	return s.ProcessPayment(ctx, order)
}

func (s *Stripe) ProcessPayment(ctx context.Context, order Order) (string, error) {
	if s == nil || s.client == nil {
		return "", fmt.Errorf("Stripe client is not initialized")
	}
	if strings.TrimSpace(STRIPE_SECRET_KEY) == "" {
		return "", fmt.Errorf("STRIPE_SECRET_KEY is not configured")
	}
	if strings.TrimSpace(order.ID) == "" {
		return "", fmt.Errorf("order ID is required")
	}

	total, currency, err := totalOrderPrice(order)
	if err != nil {
		return "", fmt.Errorf("calculate total for order %q: %w", order.ID, err)
	}

	params := &stripe.CheckoutSessionCreateParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL:        stripe.String("https://example.com/success"),
		CancelURL:         stripe.String("https://example.com/cancel"),
		ClientReferenceID: stripe.String(order.ID),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
					Currency: stripe.String(strings.ToLower(currency)),
					ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{
						Name: stripe.String("Order " + order.ID),
					},
					UnitAmount: stripe.Int64(total),
				},
				Quantity: stripe.Int64(1),
			},
		},
	}

	session, err := s.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("create checkout session for order %q: %w", order.ID, err)
	}
	if session == nil || strings.TrimSpace(session.URL) == "" {
		return "", fmt.Errorf("Stripe returned an empty checkout session URL for order %q", order.ID)
	}


	return session.URL, nil
}

func totalOrderPrice(order Order) (int64, string, error) {
	var total int64

	const maxInt64 = int64(1<<63 - 1)

	if len(order.Items) == 0 {
		return 0, "", fmt.Errorf("order has no items")
	}

	currency := order.Items[0].CurrencyCode
	if currency == "" {
		return 0, "", fmt.Errorf("order item has no currency")
	}

	for i, item := range order.Items {
		quantity := int64(item.Quantity)
		unitPrice := int64(item.UnitPriceMinor)

		if quantity <= 0 || unitPrice <= 0 {
			return 0, "", fmt.Errorf("item %d has invalid quantity or price", i)
		}
		if item.CurrencyCode == "" {
			return 0, "", fmt.Errorf("item %d has no currency", i)
		}
		if item.CurrencyCode != currency {
			return 0, "", fmt.Errorf("item %d uses currency %q; all order items must use %q", i, item.CurrencyCode, currency)
		}

		if unitPrice > maxInt64/quantity {
			return 0, "", fmt.Errorf("item %d price overflows int64", i)
		}

		itemTotal := quantity * unitPrice

		if total > maxInt64-itemTotal {
			return 0, "", fmt.Errorf("total price overflows int64 at item %d", i)
		}

		total += itemTotal
	}

	return total, currency, nil
}
