package main

import "fmt"

func main() {
	type Person struct {
		name string
		age int
		isStudent bool
	}

	john := Person{
		name: "John Doe",
		age: 25,
		isStudent: true,
	}

	fmt.Printf("Name: %s\n", john.name)

	fmt.Printf("Age: %d\n", john.age)

	fmt.Printf("Is Student: %t\n", john.isStudent)
	
}