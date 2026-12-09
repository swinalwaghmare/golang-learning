package main

import (
	"fmt"
	"sort"
)

func addWord(counter map[string]int, word string) {
	counter[word]++
}

func getCount(counter map[string]int, word string) int {
	value := counter[word] 
	return value
}

func removeWord(counter map[string]int, word string) bool {
	_, exists := counter[word]
	if exists {
		delete(counter, word)
		return true
	}
	return false
}

func printWordCounts(counter map[string]int) {
	words := make([]string, 0, len(counter))
	for word := range counter {
		words = append(words, word)
	}

	sort.Strings(words)

	for _, word := range words {
		fmt.Printf("%s: %d\n", word, counter[word])
	}

}


func main() {
	wordCounter := make(map[string]int)

	words := []string{"apple", "banana", "apple", "orange", "banana", "apple"}
	for _, word := range words {
		addWord(wordCounter, word)
	}

	fmt.Println(wordCounter)

	fmt.Println("Word counts:")
	printWordCounts(wordCounter)

	// Get count for specific words
	fmt.Printf("\nCount for 'apple': %d\n", getCount(wordCounter, "apple"))
	fmt.Printf("Count for 'grape': %d\n", getCount(wordCounter, "grape"))

	// Remove a word
	removed := removeWord(wordCounter, "banana")
	fmt.Printf("\nRemoved 'banana': %v\n", removed)

	// Try to remove a non-existent word
	removed = removeWord(wordCounter, "grape")
	fmt.Printf("Removed 'grape': %v\n", removed)
	
	// Print the final word counts
	fmt.Println("\nFinal word counts:")
	printWordCounts(wordCounter)
}