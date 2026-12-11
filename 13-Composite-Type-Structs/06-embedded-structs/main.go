package main

import "fmt"

type Address struct {
	Street string
	City string
	ZipCode string
}

type Person struct {
	Name string
	Age int
	Address
}

func main() {
	person := Person{
		Name: "Alice",
		Age: 30,
		Address: Address{
			Street: "123 Main St",
			City: "Wonderland",
			ZipCode: "12345",
		},
	}

	fmt.Println("Name:", person.Name)
	fmt.Println("Age:", person.Age)

	fmt.Println("Street:", person.Street)
	fmt.Println("City:", person.City)
	fmt.Println("ZipCode:", person.ZipCode)
	
}
