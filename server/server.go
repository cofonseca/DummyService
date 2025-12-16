package server

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "dummyservice/gen/proto"

	fake "github.com/brianvoe/gofakeit/v7"
	"google.golang.org/grpc"
)

// Server
type server struct {
	pb.UnimplementedCustomerMgmtServer
}

func (s *server) GetCustomer(context.Context, *pb.Uuid) (*pb.CustomerDetails, error) {
	// GoFakeIt Initialization
	fake.Seed(0)

	// Customer
	type Customer struct {
		Uuid      string            `fake:"{uuid}"`
		FirstName string            `fake:"{firstname}"`
		LastName  string            `fake:"{lastname}"`
		Email     string            `fake:"{email}"`
		Phone     string            `fake:"{phone}"`
		Address   *fake.AddressInfo `fake:"{address}"` // mocks the entire address
	}

	var cust Customer
	err := fake.Struct(&cust)
	if err != nil {
		return nil, err
	}

	return &pb.CustomerDetails{
		Uuid:          cust.Uuid,
		FirstName:     cust.FirstName,
		LastName:      cust.LastName,
		Email:         cust.Email,
		Phone:         cust.Phone,
		StreetAddress: "123 Main Street",
		City:          cust.Address.City,
		State:         cust.Address.State,
		Zip:           cust.Address.Zip,
	}, nil
}

func Start() error {
	fmt.Println("starting server...")

	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("Failed to start TCP listener on port 9000: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCustomerMgmtServer(grpcServer, &server{})

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve %s", err)
	}

	return nil
}
