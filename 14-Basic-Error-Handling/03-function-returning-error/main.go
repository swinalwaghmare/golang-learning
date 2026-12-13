package main

import (
	"fmt"
	"errors"
)

func validateUsername(username string) error {
	if len(username) < 3{
		return errors.New("username too short")
	} 
	return nil
}

func main() {
	validName := "bob123"
	err1 := validateUsername(validName)
	if err1 != nil {
		fmt.Printf("%s is invalid: %v\n", validName, err1)
	} else {
		fmt.Printf("%s is valid!\n", validName)
	}

	invalidName := "ab"
		err2 := validateUsername(invalidName)
		if err2 != nil {
			fmt.Printf("%s is invalid: %v\n", invalidName, err2)
		} else {
			fmt.Printf("%s is valid!\n", invalidName)
	}
}