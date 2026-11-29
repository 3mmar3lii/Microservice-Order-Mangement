package rabbitmq

import (
	"errors"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMq struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	url     string
	mux     sync.Mutex
}

func NewRabbitMq(url string) (*RabbitMq, error) {
	r := &RabbitMq{url: url}
	if err := r.Connect(); err != nil {
		return &RabbitMq{}, errors.New("Error While open connection with rabbit mq server ")
	}
	return r, nil
}

func (r *RabbitMq) Connect() error {

	conn, err := amqp.Dial(r.url)
	if err != nil {
		return r.failOnError(err, "Failed to connect to RabbitMQ")
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return r.failOnError(err, "Failed to open a channel")
	}

	r.channel = channel
	r.conn = conn

	return nil
}

func (r *RabbitMq) QueueDeclare(cfg QueueConfig) error {

	r.mux.Lock()
	defer r.mux.Unlock()
	

	if r.channel == nil {
		return errors.New("rabbitmq channel is not initialized")
	}

	_, err := r.channel.QueueDeclare(cfg.Name,
		cfg.Durable,
		cfg.AutoDelete,
		cfg.Exclusive,
		cfg.NoWait,
		cfg.Args)

	if err != nil {
		return err
	}

	return nil
}

func (r *RabbitMq) failOnError(err error, msg string) error {
	if err != nil {
		return fmt.Errorf("%s: %s", msg, err)
	}
	return nil
}

func (r *RabbitMq) Close() {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}
