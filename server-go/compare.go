package main

import (
	"encoding/json"
	"fmt"
	"go-protobuf/pb"
	"log"

	"google.golang.org/protobuf/proto"
)

func compare() {
	// Khoi tao du lieu
	order := &pb.Order{
		OrderId: 101,
		Items: []*pb.Product{
			{Id: 1, Name: "Keyboard", Price: 3.0},
			{Id: 2, Name: "Mouse", Price: 4.0},
		},
	}

	pData, err := proto.Marshal(order)
	if err != nil {
		log.Fatalln("Loi ma hoa: ", err)
	}

	jData, err := json.Marshal(order)
	if err != nil {
		log.Fatalln("Loi ma hoa: ", err)
	}

	newOrder := pb.Order{}
	if err := proto.Unmarshal(pData, &newOrder); err != nil {
		log.Fatalln("Loi giai ma: ", err)
	}

	fmt.Printf("Order ID: %d\n", newOrder.OrderId)
	fmt.Printf("Product Name : %s\n", newOrder.GetItems()[0].GetName())

	// So sanh kich thuoc
	fmt.Println("--- SO SÁNH KÍCH THƯỚC ---")
	fmt.Printf("Protobuf size: %d bytes\n", len(pData))
	fmt.Printf("JSON size: %d bytes\n", len(jData))

	fmt.Println("--- DỮ LIỆU THỰC TẾ ---")
	fmt.Printf("Protobuf (Binary): %v \n", pData)
	fmt.Printf("JSON (String): %s \n", string(jData))
}
