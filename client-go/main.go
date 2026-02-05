package main

import (
	"client-go/proto"
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// connect to gRPC server
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Cannot connect server %v", err)
	}
	defer conn.Close()

	// create client
	client := proto.NewOrderServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req := proto.OrderRequest{OrderId: 999}
	res, err := client.GetOrderStatus(ctx, &req)
	if err != nil {
		log.Fatalf("Call GetOrderStatus failed %v", err)
	}

	fmt.Printf("Trang thai: %s\n", res.GetStatus())
	fmt.Printf("Giao hang du kien: %s\n", res.GetEstimatedDelivery())
}
