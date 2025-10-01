package main

import "fmt"

// addItems adds new items and their prices to the shopping list
func addItems(names []string, prices []float64, newNames []string, newPrices []float64) ([]string, []float64) {
	var newAddedName []string
    var newAddedPrice []float64
    newAddedName = append(newAddedName, names...)
    newAddedName = append(newAddedName, newNames...)
    newAddedPrice = append(newAddedPrice, prices...)
    newAddedPrice = append(newAddedPrice, newPrices...)

	return newAddedName, newAddedPrice
}

// removeItem removes an item at the specified index
func removeItem(names []string, prices []float64, index int) ([]string, []float64) {
	newNames := append(names[:index], names[index+1:]...)
    newPrices := append(prices[:index], prices[index+1:]...)
	return newNames, newPrices
}

// findExpensiveItems returns items with prices above the threshold
func findExpensiveItems(names []string, prices []float64, threshold float64) []string {
	var overPrice []string
    for i := 0; i < len(prices); i++ {
        if prices[i] > threshold {
            overPrice = append(overPrice, names[i])
        }
    }

	return overPrice
}

// calculateTotalCost returns the sum of all prices
func calculateTotalCost(prices []float64) float64 {
	var total float64
    for _, value := range prices {
        total += value
    }
	return total
}

func main() {
	// Initialize empty shopping lists
	names := []string{}
	prices := []float64{}
	
	// Add initial items
	initialNames := []string{"Apples", "Milk", "Bread"}
	initialPrices := []float64{2.99, 3.49, 2.29}
	
	names, prices = addItems(names, prices, initialNames, initialPrices)
	
	// Print the initial shopping list
	fmt.Println("Initial Shopping List:")
	for i := range names {
		fmt.Printf("%d. %s - $%.2f\n", i, names[i], prices[i])
	}
	
	// Calculate and print total cost
	total := calculateTotalCost(prices)
	fmt.Printf("\nTotal Cost: $%.2f\n", total)
	
	// Find and print expensive items
	priceThreshold := 3.00
	expensiveItems := findExpensiveItems(names, prices, priceThreshold)
	
	fmt.Printf("\nExpensive Items (above $%.2f):\n", priceThreshold)
	for _, item := range expensiveItems {
		fmt.Println(item)
	}
	
	// Add a new item
	names, prices = addItems(names, prices, []string{"Cheese"}, []float64{4.99})
	
	// Remove an item
	names, prices = removeItem(names, prices, 1)
	fmt.Println("\nRemoved item at index 1")
	
	// Print the final shopping list
	fmt.Println("\nFinal Shopping List:")
	for i := range names {
		fmt.Printf("%d. %s - $%.2f\n", i, names[i], prices[i])
	}
}
