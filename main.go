package main

import (
	"context"
	"errors"
	"fmt"
	"projectGo/gen/order"
)

type OrderStatus int

type CreateOrderRequest struct{
		UserId 		string
		FromAddress string
		ToAddress 	string
		Price 		float64
}

type CreateOrderResponse struct{
		OrderId string
		Status  string
		Message string
}

type OrderServer struct{
	NameComp string
	order.UnimplementedOrderServiceServer
}

const (
	StatusNew OrderStatus = iota
	StatusSearching 
	StatusCompleted
)

func(s OrderStatus) String() string{
	switch s {
		case StatusNew:
			return "NEW"
		case StatusSearching:
			return "SEARCHING"
		case StatusCompleted:
			return "COMPLETED"
		default:
			return "UNKNOWN"
		}
}

func(s *OrderServer) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*CreateOrderResponse, error){
	if err := ctx.Err(); err != nil{
		return nil, err
	}
	if req.FromAddress == ""{
		return nil, errors.New("Address is nil")
	}
	
	mockID := "taxi_123"

	status := fmt.Sprintf("Status: %s", StatusCompleted.String())
	
	msg := fmt.Sprintf("The order has been accepted into the company's system %s", s.NameComp)

	return &CreateOrderResponse{
		OrderId: mockID,
		Status: status,
		Message: msg,
	}, nil
}

func main() {
	server := OrderServer{
		NameComp: "Sh1r0 Highload Taxi Jakarta",
	}

	ctx := context.Background()

	textRequest := &CreateOrderRequest{
			UserId: "user_456",
			FromAddress: "St. Pushkina, b. 10",
			ToAddress: "St. Chekhov, b. 5",
			Price: 350.0,
	}
	
	response, err := server.CreateOrder(ctx, textRequest)
	if err != nil{
			fmt.Println("Error: ", err)
			return
	}
fmt.Printf("Response server:\nID: %v\nStatus: %v\nMessage: %v\n", response.OrderId, response.Status, response.Message)
}