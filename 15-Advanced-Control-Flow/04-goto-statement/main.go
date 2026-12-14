package main

import (
	"fmt"
	"strconv"
)

func main() {
	var maxRetriesStr string
	var successAttemptStr string 
	fmt.Scanln(&maxRetriesStr)
	fmt.Scanln(&successAttemptStr)

	maxRetries, _ := strconv.Atoi(maxRetriesStr)
	successAttempt, _ := strconv.Atoi(successAttemptStr)

	attempt := 1

retry:
	if attempt > maxRetries {
		fmt.Println("All attempts failed")
        return
	}

	if attempt == successAttempt {
		fmt.Printf("Attempt %d succeeded\n", attempt)
        return
	}

	fmt.Printf("Attempt %d failed\n", attempt)
	attempt++
	goto retry
	
}