package main

import (
	"errors"
	"fmt"
)

func main() {
	result,  err  := validateUsername("gopher123")
	if err  != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(result)
	}
}

func validateUsername(username string) (string, error) {
	if len(username) < 5  {
		return "", errors.New("username must be at least 5 characters long")
	}
	return "Username is valid", nil
}