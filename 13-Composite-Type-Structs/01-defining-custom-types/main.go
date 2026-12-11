package main

import "fmt"

type Temperature float64 

func main() {
	var roomTemp Temperature = 25.5

	fmt.Printf("Room temperature: %v\n", roomTemp)
	fmt.Printf("Type of roomTemp: %T\n", roomTemp)
}