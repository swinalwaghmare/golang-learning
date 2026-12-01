package main

import "fmt"

// Global variable
var message string = "Hello from global scope"

func updateMessage() {
	message = "Hello from function scope"
	fmt.Println("Inside function:", message)
}

func main() {
	fmt.Println("Before function call:", message)
	updateMessage()

	fmt.Println("After function call:", message)
}