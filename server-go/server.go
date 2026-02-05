package main

import (
	"context"
	"fmt"
	"go-protobuf/pb"
	"log"
	"net"

	"google.golang.org/grpc"
)

// 1. Định nghĩa 1 struct để thực thi Service
type server struct {
	pb.UnimplementedOrderServiceServer
}

// 2. Implement GetOrderStatus
func (s *server) GetOrderStatus(ctx context.Context, req *pb.OrderRequest) (*pb.OrderResponse, error) {
	log.Printf("Kiem tra don hang co ID: %d \n", req.GetOrderId())

	return &pb.OrderResponse{
		Status:            "Dang giao hang",
		EstimatedDelivery: "Ngay mai, 10:00 AM",
	}, nil
}

func main() {
	// Khoi tao TCP listener
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Co loi xay ra: %+v", err)
	}

	// Tao gRPC Server
	grpcServer := grpc.NewServer()

	// Dang ky service voi gRPC Server
	pb.RegisterOrderServiceServer(grpcServer, &server{})

	fmt.Println("gRPC Server dang chay ta port :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Loi khi chay server: %+v", err)
	}
}
