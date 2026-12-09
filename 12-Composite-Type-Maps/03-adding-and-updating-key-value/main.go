package main

import (
	"fmt"
	"sort"
)

func main() {
	favoriteFruits := map[string]string{
		"Alice": "Apple",
		"Bob": "Banana",
		"Carol": "Cherry",
	}

	favoriteFruits["David"] = "Dragon Fruit"

	favoriteFruits["Bob"] = "Blueberry"

	var names []string
	for person := range favoriteFruits {
		names = append(names, person)
	}
	sort.Strings(names)

	fmt.Println("Updated favorite fruits")
	for _, person := range names {
		fruit := favoriteFruits[person]
		fmt.Printf("%s loves %s\n", person, fruit)
	}
	
}