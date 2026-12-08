package main

import "fmt"

func main() {
	fruits := []string{"Apple", "Banana", "Cherry", "Dragon fruit", "Elderberry"}

	for index, value := range fruits {
		fmt.Printf("%d. %s\n", index+1, value)
	}
}