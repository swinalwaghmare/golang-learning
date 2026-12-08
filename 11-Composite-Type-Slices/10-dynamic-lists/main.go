package main

import "fmt"

func addItems(names []string, prices []float64, newNames []string, newPrices []float64) ([]string, []float64) {
	names = append(names, newNames...)
	prices = append(prices, newPrices...)

	return names, prices
}

func removeItems(names []string, prices []float64, index int) ([]string, []float64) {
	if index < 0 || index >= len(names) || index >= len(prices) {
		return names, prices
	}

	names = append(names[:index], names[index+1:]...)
	prices = append(prices[:index], prices[index+1:]...)

	return names, prices
}

func findExpensiveItems(names []string, prices []float64, threshold float64) []string {
	var result []string
	
	for index, value := range prices {
		if value > threshold{
			result = append(result, names[index])
		}
	}
	return result
}

func calculateTotalCost(prices []float64) float64 {
	total := float64(0)
	for _, value := range prices{
		total += value	
	}
	return float64(total) 
}

func main() {
	names := []string{}
	prices := []float64{}

	initialNames := []string{"Apples", "Milk", "Bread"}
	initialPrices := []float64{2.99, 3.49, 2.29}

	names, prices = addItems(names, prices, initialNames, initialPrices)

	fmt.Println("Initial Shopping List:")
		for i := range names {
			fmt.Printf("%d. %s - $%.2f\n", i, names[i], prices[i])
		}

	total := calculateTotalCost(prices)
	fmt.Printf("\nTotal Cost: $%.2f\n", total)

	priceThreshold := 3.00
	expensiveItems := findExpensiveItems(names, prices, priceThreshold)

	fmt.Printf("\nExpensive Items (above $%.2f):\n", priceThreshold)
		for _, item := range expensiveItems {
			fmt.Println(item)
		}

	names, prices = addItems(names, prices, []string{"Cheese"}, []float64{4.99})
	
	names, prices = removeItems(names, prices, 1)
	fmt.Println("\nRemoved item at index 1")

	fmt.Println("\nFinal Shopping List:")
		for i := range names {
			fmt.Printf("%d. %s - $%.2f\n", i, names[i], prices[i])
	}
}