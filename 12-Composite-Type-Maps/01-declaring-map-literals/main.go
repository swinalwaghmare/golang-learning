package main

import "fmt"

func main() {
	capitals := map[string]string{
		"France": "Paris",
		"Japan": "Tokyo",
		"Brazil": "Brasilia",
	}

	fmt.Println(capitals)

	fmt.Println("The capital of japan is:", capitals["Japan"])
}