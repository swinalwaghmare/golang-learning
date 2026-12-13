package main

import (
	"fmt"
	"errors"
)

func main(){
	err := generateError()

	if err != nil {
		fmt.Printf("Error occurred: %s\n", err)
	}

	fmt.Println("Program completed successfully")

	
}

func generateError() error {
	return errors.New("something went wrong")
}