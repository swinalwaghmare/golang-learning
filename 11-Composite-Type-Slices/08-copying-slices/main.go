package main

import "fmt"

func main() {
	source := []string{"apple", "banana", "cherry", "date"}

	destination := make([]string, 3)

	copy(destination, source)
	
	fmt.Println("Destination slice:", destination)
}