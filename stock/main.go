package main

import (
	"context"
	"log"
	"net"

	"github.com/ammar-alaa/common"
	pb "github.com/ammar-alaa/common/api"
	grpcutil "github.com/ammar-alaa/common/grpc"
	postgres "github.com/ammar-alaa/common/postgres"
	"github.com/ammar-alaa/common/rabbitmq"
	_ "github.com/joho/godotenv/autoload"
	"google.golang.org/grpc"
)

var (
	OrderAddr    = common.EnvString("ORDER_ADDR", "localhost:2000")
	StockAddr    = common.EnvString("STOCK_ADDR", "localhost:2001")
	StockConnStr = common.EnvString("STOCK_DB_URL", "")
	RABBITMQ_URL = common.EnvString("RABBITMQ_URL", "")
)

func main() {
	if StockConnStr == "" {
		log.Fatal("STOCK_DB_URL is required")
	}
	if RABBITMQ_URL == "" {
		log.Fatal("RABBITMQ_URL is required")
	}

	// Client for order service
	conn, err := grpcutil.Dial(OrderAddr)
	if err != nil {
		log.Fatalf("failed to create order service client for %s: %v", OrderAddr, err)
	}
	orderClient := pb.NewOrderServiceClient(conn)

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, StockConnStr)
	if err != nil {
		log.Fatalf("failed to connect to stock db: %v", err)
	}

	rmq, rabbitErr := rabbitmq.NewRabbitMq(RABBITMQ_URL)
	if rabbitErr != nil {
		log.Fatalf("Error in stock service %s", rabbitErr)
	}

	// insure queue is exist
	if err := rmq.QueueDeclare(rabbitmq.DefaultOrderPaidConfig); err != nil {
		log.Fatalf("declare order-paid queue stock service: %s", err)
	}

	store := NewPostgresStore(pool, orderClient)
	// get new handler
	orderHandler := NewUpdateOrderHandler(store)
	// inject stock store into new handler
	rabbitmq.Consume(
		ctx, rabbitmq.OrderPaidQueue,
		rabbitmq.DefaultOrderPaidConfig,
		rabbitmq.OrderPaidQueue,
		rmq,
		orderHandler.Handle,
	)

	svc := NewStockService(store)

	// gRPC server here -> get request order from order service
	lis, err := net.Listen("tcp", StockAddr)
	if err != nil {
		log.Fatalf("Failed to listen on TCP Stock Service : %v", err.Error())
	}

	grpcServer := grpc.NewServer()
	NewGRPCHandler(grpcServer, svc)

	log.Print("GRPC server start!", StockAddr)

	// listen
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve Stock Service: %v", err)
	}

	defer func() {
		if err := lis.Close(); err != nil {
			log.Fatalf("Failed to close grpc connection in Stock Service :%v", err.Error())
		}
		pool.Close()
		conn.Close()
		rmq.Close()
	}()

}
