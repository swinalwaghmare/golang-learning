package main

import "fmt"

func calculateCalories(activity string, duration int, intensity float64) float64 {
	var baseRate float64 

	switch activity {
	case "running":
		baseRate = 10
	case "swimming":
		baseRate = 8
	case "cycling":
		baseRate = 7
	default:
		baseRate = 5
	}

	return baseRate * float64(duration) * intensity
}

func main() {
	fmt.Println("Running for 30 minutes at intensity 1.2:", calculateCalories("running",30, 1.2))
}