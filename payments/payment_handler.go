package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/ammar-alaa/common"
	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

const ErrorWhileProcessPayment = "Error while processing payment; try again later"

type handler struct {
	webhookSecret  string
	paymentService *PaymentService
}

func NewHandler(webhookSecret string, paymentService *PaymentService) *handler {
	return &handler{webhookSecret: webhookSecret,
		paymentService: paymentService,
	}
}

func (p *handler) PaymentHandlerWebhook(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()
	if p == nil || strings.TrimSpace(p.webhookSecret) == "" {
		log.Print("STRIPE_WEBHOOK_SECRET is not configured")
		common.WriteError(w, http.StatusInternalServerError, ErrorWhileProcessPayment)
		return
	}

	const MaxBodyBytes = int64(65536)
	req.Body = http.MaxBytesReader(w, req.Body, MaxBodyBytes)

	payload, err := io.ReadAll(req.Body)
	if err != nil {
		log.Printf("read Stripe webhook body: %v", err)
		common.WriteError(w, http.StatusServiceUnavailable, ErrorWhileProcessPayment)
		return
	}

	signatureHeader := req.Header.Get("Stripe-Signature")
	event, err := webhook.ConstructEvent(payload, signatureHeader, p.webhookSecret)
	if err != nil {
		log.Printf("verify Stripe webhook signature: %v", err)
		common.WriteError(w, http.StatusBadRequest, ErrorWhileProcessPayment)
		return
	}

	orderPaid, err := orderPaidEventFromStripe(event)
	if err != nil {
		log.Printf("process Stripe event %s: %v", event.ID, err)
		common.WriteError(w, http.StatusBadRequest, ErrorWhileProcessPayment)
		return
	}
	if orderPaid != nil {
		if p.paymentService == nil {
			log.Print("payment service is not configured")
			common.WriteError(w, http.StatusInternalServerError, ErrorWhileProcessPayment)
			return
		}
		if err := p.paymentService.PaymentSucceeded(req.Context(), orderPaid.ID); err != nil {
			log.Printf("handle successful payment for order %s: %v", orderPaid.ID, err)
			common.WriteError(w, http.StatusInternalServerError, ErrorWhileProcessPayment)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func orderPaidEventFromStripe(event stripe.Event) (*Order, error) {
	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted, stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded:
		var session stripe.CheckoutSession
		if err := decodeStripeEventObject(event, &session); err != nil {
			return nil, fmt.Errorf("decode checkout session event: %w", err)
		}
		log.Printf("Checkout session %s completed with payment status %s", session.ID, session.PaymentStatus)
		if session.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
			return nil, nil
		}
		if strings.TrimSpace(session.ClientReferenceID) == "" {
			return nil, fmt.Errorf("checkout session %s has no client reference ID", session.ID)
		}
		return &Order{
			ID:     session.ClientReferenceID,
			Status: "paid",
		}, nil
	}

	log.Printf("Ignoring Stripe event type: %s", event.Type)
	return nil, nil
}

func decodeStripeEventObject(event stripe.Event, target any) error {
	if event.Data == nil {
		return fmt.Errorf("event %q has no data", event.ID)
	}
	if err := json.Unmarshal(event.Data.Raw, target); err != nil {
		return fmt.Errorf("decode event object: %w", err)
	}
	return nil
}

func (h *handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/webhook/payment", h.PaymentHandlerWebhook)
}
