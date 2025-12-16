package main

import "dummyservice/server"

func main() {
	if err := server.Start(); err != nil {
		panic(err)
	}

	/*

		// Declare and assign value to single Variable
		message := "Names:"

		// Declare multiple variables at once
		var name1, name2, name3 string

		// Assign values to previosuly declared variables
		name1 = "corey"
		name2 = "derrick"
		name3 = "nathan"

		// Declare multiple variables and assign values at the same time
		var name4, name5 string = "brody", "penny"

		// Print multiple variabels as a string
		fmt.Println(message, name1, name2, name3, name4, name5)

		// For loop examples
		for i := 0; i < 5; i++ {
			fmt.Println("i is ", i)
		}

		num := 10
		for num < 15 {
			fmt.Println("num is", num)
			num += 1
		}

		// Switch statement
		switch os := runtime.GOOS; os {
		case "linux":
			fmt.Print("Your OS is Linux")
		case "windows":
			fmt.Println("Your OS is Windows")
		default:
			fmt.Println("Your OS is ", os)
		}

		// GoFakeIt Implementatio
		gofakeit.Seed(0)

		// Struct with fake data
		type Customer struct {
			Uuid      uint32                `fake:"{uuid}"`
			FirstName string                `fake:"{firstname}"`
			LastName  string                `fake:"{lastname}"`
			Email     string                `fake:"{email}"`
			Phone     string                `fake:"{phone}"`
			Address   *gofakeit.AddressInfo `fake:"{address}"` // mocks the entire address
		}

		// Creates a new customer based on the struct above
		var cust Customer
		err := gofakeit.Struct(&cust)
		if err != nil {
			fmt.Println(err)
		}

		// Returns the customer's city from the address object
		fmt.Println(cust.Phone)

	*/
}
