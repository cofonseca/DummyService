package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	pb "dummyservice/gen/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	defer conn.Close()

	client := pb.NewCustomerMgmtClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("First Name:")
	firstName, _ := reader.ReadString('\n')
	fmt.Println("Last Name:")
	lastName, _ := reader.ReadString('\n')
	fmt.Println("Email:")
	email, _ := reader.ReadString('\n')
	fmt.Println("Phone:")
	phone, _ := reader.ReadString('\n')
	fmt.Println("Street Address:")
	streetAddress, _ := reader.ReadString('\n')
	fmt.Println("City:")
	city, _ := reader.ReadString('\n')
	fmt.Println("State:")
	state, _ := reader.ReadString('\n')
	fmt.Println("Zip:")
	zip, _ := reader.ReadString('\n')

	// Client calls a NewCustomer RPC that passes in a customer message and returns a uuid
	res, err := client.NewCustomer(ctx, &pb.Customer{
		FirstName:     strings.TrimSpace(firstName),
		LastName:      strings.TrimSpace(lastName),
		Email:         strings.TrimSpace(email),
		Phone:         strings.TrimSpace(phone),
		StreetAddress: strings.TrimSpace(streetAddress),
		City:          strings.TrimSpace(city),
		State:         strings.TrimSpace(state),
		Zip:           strings.TrimSpace(zip),
	})

	if err != nil {
		log.Fatalf("Failed to create customer: %v", err)
	}

	fmt.Printf("Customer created with UUID: %s\n", res.Uuid)
}
