// Returning a single value in go
package main

import "fmt"

func getGreeting(hours int) string {

	if hours < 12 {
		return "Good morning"
	} else if hours > 12 && hours < 18 {
		return "Good afternoon"
	} else {
		return "Good evening"
	}


}

func main() {
	morningHour := 8
	afternoonHour := 15
    eveningHour := 20

	fmt.Println("At", morningHour, "hours:", getGreeting(morningHour))
	fmt.Println("At", afternoonHour, "hours:", getGreeting(afternoonHour))
    fmt.Println("At", eveningHour, "hours:", getGreeting(eveningHour))
}