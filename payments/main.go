package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/ammar-alaa/common"
	rabbitmq "github.com/ammar-alaa/common/rabbitmq"
	_ "github.com/joho/godotenv/autoload"
)

var (
	RABBITMQ_URL          = common.EnvString("RABBITMQ_URL", "amqp://ammar:secret@localhost:5672/")
	PAYMENT_ADDRS         = common.EnvString("PAYMENT_ADDRS", "localhost:5500")
	STRIPE_WEBHOOK_SECRET = common.EnvString("STRIPE_WEBHOOK_SECRET", "")
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	rmq, err := rabbitmq.NewRabbitMq(RABBITMQ_URL)
	if err != nil {
		return err
	}
	defer rmq.Close()

	if err := rmq.QueueDeclare(rabbitmq.DefaultOrderCreatedConfig); err != nil {
		return fmt.Errorf("declare order-created queue: %w", err)
	}
	if err := rmq.QueueDeclare(rabbitmq.DefaultOrderPaidConfig); err != nil {
		return fmt.Errorf("declare order-paid queue: %w", err)
	}

	stripeSvc := NewStripe()
	orderPaidPublisher := NewRabbitMQOrderPaidPublisher(rmq)
	paymentSvc := NewPaymentService(stripeSvc, orderPaidPublisher)
	orderHandler := NewOrderHandler(paymentSvc)
	if err := rabbitmq.Consume(
		ctx,
		rabbitmq.OrderCreatedQueue,
		rabbitmq.DefaultOrderCreatedConfig,
		rabbitmq.OrderCreatedQueue,
		rmq,
		orderHandler.Handle,
	); err != nil {
		return fmt.Errorf("Error start order-created consumer: %w", err)
	}

	mux := http.NewServeMux()
	handler := NewHandler(STRIPE_WEBHOOK_SECRET, paymentSvc)
	handler.RegisterRoutes(mux)
	server := &http.Server{
		Addr:    PAYMENT_ADDRS,
		Handler: mux,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Listening for incoming webhooks on %s", PAYMENT_ADDRS)
		serverErr <- server.ListenAndServe()
	}()

	log.Printf("Listening for order-created events on %s", rabbitmq.OrderCreatedQueue)

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down payment HTTP server: %w", err)
		}
		return nil
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("payment HTTP server failed: %w", err)
	}
}
