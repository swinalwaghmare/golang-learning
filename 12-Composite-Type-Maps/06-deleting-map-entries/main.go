package main

import "fmt"

func main() {
	inventory := map[string]int{
		"pen":    15,
		"pencil": 10,
		"paper":  25,
		"eraser": 5,
	}

	fmt.Println("Initial inventory:", inventory)

	delete(inventory, "pencil")

	fmt.Println("Updated inventory:", inventory)

	_, exists := inventory["pencil"]
	fmt.Println("Does 'pencil' exists in inventory?", exists)
}