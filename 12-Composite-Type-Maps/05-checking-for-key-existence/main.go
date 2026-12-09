package main

import "fmt"

func main() {
	grades := map[string]int{
		"John": 85,
		"Sarah": 92,
		"Mike":  78,
		"Lisa":  95,
	}

	studentToCheck := "Emma"

	_, exists := grades[studentToCheck]

	if exists {
		fmt.Printf("%s's grade exists in the map\n", studentToCheck)
	} else {
		fmt.Printf("%s's grade does not exist in the map\n", studentToCheck)
	}
}