package main

import (
	"fmt"
	"strconv"
)

func main() {
	var threatLevel string
	var maxZoneStr string
	fmt.Scanln(&threatLevel)
	fmt.Scanln(&maxZoneStr)

	maxZones, _ := strconv.Atoi(maxZoneStr)

	zones := [][]string{
		{"low", "medium", "low"},
        {"medium", "high", "low"},
        {"critical", "medium", "high"},
        {"low", "critical", "medium"},
	}

	found := false

	search:
    for i := 0; i < maxZones && i < len(zones); i++ {
        for j := 0; j < len(zones[i]); j++ {
            if zones[i][j] == threatLevel {
                fmt.Printf("Threat found at zone %d position %d\n", i, j)
                found = true
                break search
            }
        }
    }
	
    if !found {
        fmt.Println("Threat not found in searched zones")
    }
	
    switch threatLevel {
    case "critical":
        fmt.Println("CRITICAL: Lockdown initiated!")
        fallthrough
    case "high":
        fmt.Println("HIGH: Security breach detected!")
        fallthrough
    case "medium":
        fmt.Println("MEDIUM: Increased monitoring active")
    case "low":
        fmt.Println("LOW: Standard security protocols")
    }
}