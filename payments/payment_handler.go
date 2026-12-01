package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/ammar-alaa/common"
	_ "github.com/joho/godotenv/autoload"
	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

const ErrorWhileProcessPayment = "Error while processing payment; try again later"

var STRIPE_WEBHOOK_SECRET = common.EnvString("STRIPE_WEBHOOK_SECRET", "")

type handler struct{}

func NewHandler() *handler {
	return &handler{}
}

func (p *handler) PaymentHandlerWebhook(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()
	if STRIPE_WEBHOOK_SECRET == "" {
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
	event, err := webhook.ConstructEvent(payload, signatureHeader, STRIPE_WEBHOOK_SECRET)
	if err != nil {
		log.Printf("verify Stripe webhook signature: %v", err)
		common.WriteError(w, http.StatusBadRequest, ErrorWhileProcessPayment)
		return
	}

	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted:
		var session stripe.CheckoutSession
		if err := decodeStripeEventObject(event, &session); err != nil {
			log.Printf("decode checkout session event: %v", err)
			common.WriteError(w, http.StatusBadRequest, ErrorWhileProcessPayment)
			return
		}
		log.Printf("Checkout session %s completed with payment status %s", session.ID, session.PaymentStatus)
	case stripe.EventTypePaymentIntentSucceeded:
		var paymentIntent stripe.PaymentIntent
		if err := decodeStripeEventObject(event, &paymentIntent); err != nil {
			log.Printf("decode payment intent event: %v", err)
			common.WriteError(w, http.StatusBadRequest, ErrorWhileProcessPayment)
			return
		}
		log.Printf("Payment intent %s succeeded for %d", paymentIntent.ID, paymentIntent.Amount)
	case stripe.EventTypePaymentMethodAttached:
		var paymentMethod stripe.PaymentMethod
		if err := decodeStripeEventObject(event, &paymentMethod); err != nil {
			log.Printf("decode payment method event: %v", err)
			common.WriteError(w, http.StatusBadRequest, ErrorWhileProcessPayment)
			return
		}
		log.Printf("Payment method %s attached", paymentMethod.ID)
	default:
		log.Printf("Ignoring unhandled Stripe event type: %s", event.Type)
	}

	w.WriteHeader(http.StatusOK)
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
