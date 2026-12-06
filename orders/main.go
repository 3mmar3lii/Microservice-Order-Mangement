package main

import (
	"context"
	"log"
	"net"

	"github.com/ammar-alaa/common"
	_ "github.com/joho/godotenv/autoload"
	"google.golang.org/grpc"

	pb "github.com/ammar-alaa/common/api"
	grpcutil "github.com/ammar-alaa/common/grpc"
	postgres "github.com/ammar-alaa/common/postgres"
	rabbitmq "github.com/ammar-alaa/common/rabbitmq"
)

var (
	grpcAddr      = common.EnvString("GRPC_ADDR", "localhost:2000")
	ORDERS_DB_URL = common.EnvString("ORDERS_DB_URL", "")
	STOCK_ADDR    = common.EnvString("STOCK_ADDR", "localhost:2001")
	RABBITMQ_URL  = common.EnvString("RABBITMQ_URL", "")
)

func main() {
	if ORDERS_DB_URL == "" {
		log.Fatal("ORDERS_DB_URL is required")
	}
	if RABBITMQ_URL == "" {
		log.Fatal("RABBITMQ_URL is required")
	}

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, ORDERS_DB_URL)
	if err != nil {
		log.Fatalf("failed to connect to order db: %v", err)
	}
	conn, err := grpcutil.Dial(STOCK_ADDR)
	if err != nil {
		log.Fatal("Error while opening the stock service connection ", err)
	}

	stockClient := pb.NewStockServiceClient(conn)

	// Store creation
	store := NewPostgresOrderStore(ctx, pool)
	// Inject rabbit mq into order service
	rmq, err := rabbitmq.NewRabbitMq(RABBITMQ_URL)
	if err != nil {
		log.Fatalf("Error while inlize the rabbit mq  in order service : %v", err.Error())
	}
	// Pass here the order created config on bootstrap
	rmq.QueueDeclare(rabbitmq.DefaultOrderCreatedConfig)
	// Pass store to service layer
	svc := NewService(store, stockClient, rmq)

	// 1. Initialize TCP listener on port 2000
	lis, err := net.Listen("tcp", grpcAddr)

	if err != nil {
		log.Fatalf("Failed to listen on TCP Order Service : %v", err.Error())
	}
	grpcServer := grpc.NewServer()

	NewGRPCHandler(grpcServer, svc)

	log.Print("GRPC server start!", grpcAddr)

	// listen
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve Order Service : %v", err)
	}

	defer func() {
		lis.Close()
		conn.Close()
		pool.Close()
		rmq.Close()
	}()

}
