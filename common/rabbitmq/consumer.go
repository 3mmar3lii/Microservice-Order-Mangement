package rabbitmq

import (
	"context"
	"log"
)

// MessageHandler processes the raw message bytes. Return nil to Ack, or an error to Nack.
type MessageHandler func(ctx context.Context, body []byte)  error

func Consume(ctx context.Context, queueName string, cfg QueueConfig, consumerTag string, rabbitMQ *RabbitMq, handler MessageHandler) error {

	msgs, err := rabbitMQ.channel.ConsumeWithContext(
		ctx,
		queueName,
		consumerTag,
		false,
		cfg.Exclusive, // exclusive
		false,         // noLocal (must be false in RabbitMQ)
		cfg.NoWait,    // noWait
		cfg.Args,      // args
	)
	if err != nil {
		return err
	}

	// Listen for messages in a background goroutine until ctx is canceled or channel closes
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case d, ok := <-msgs:
				if !ok {
					return // RabbitMQ channel closed
				}

				err := handler(ctx, d.Body);
				if  err != nil {
					log.Printf("error processing message from %s: %v", queueName, err)
					// Nack(multiple: false, requeue: true) puts the message back in the queue to retry
					_ = d.Nack(false, true)
					continue
				}

				// Ack(multiple: false) tells RabbitMQ the message was processed safely
				_ = d.Ack(false)
			}
		}
	}()

	return nil
}
