package main

import (
	"fmt"
)

func openfile(filename string) error {
	if filename == "data.txt"  {
		return nil
	} else {
		return  fmt.Errorf("file %s not found", filename)
	}
}

func main() {
	filename := "config.txt"

	err := openfile(filename)

	if err != nil {
		fmt.Println("Error:",err)
		return
	}
	fmt.Println("File opened successfully")
	
}