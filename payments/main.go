package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/ammar-alaa/common"
	_ "github.com/joho/godotenv/autoload"
	rabbitmq "github.com/ammar-alaa/common/rabbitmq"
)

var (
	RABBITMQ_URL = common.EnvString("RABBITMQ_URL", "amqp://ammar:secret@localhost:5672/")
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	rmq, err := rabbitmq.NewRabbitMq(RABBITMQ_URL)
	if err != nil {
		log.Fatalf("initialize RabbitMQ: %v", err)
	}
	defer rmq.Close()

	if err := rmq.QueueDeclare(rabbitmq.DefaultOrderCreatedConfig); err != nil {
		log.Fatalf("declare order-created queue: %v", err)
	}

	stripeSvc := NewStripe()
	paymentSvc := NewPaymentService(stripeSvc)
	orderHandler := NewStripeOrderCreatedHandler(paymentSvc)
	if err := rabbitmq.Consume(
		ctx,
		rabbitmq.OrderCreatedQueue,
		rabbitmq.DefaultOrderCreatedConfig,
		rabbitmq.OrderCreatedQueue,
		rmq,
		orderHandler.Handle,
	); err != nil {
		log.Fatalf("start order-created consumer: %v", err)
	}

	log.Printf("Listening for order-created events on %s", rabbitmq.OrderCreatedQueue)
	<-ctx.Done()
}
