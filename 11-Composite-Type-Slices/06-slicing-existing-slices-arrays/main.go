package main

import "fmt"

func main() {
	fruits := []string{"apple", "banana", "orange", "grape", "kiwi"}

	firstThree := fruits[:3]

	lastTwo := fruits[3:]

	fmt.Println("First three fruits:", firstThree)
	fmt.Println("Last two fruits:", lastTwo)
}