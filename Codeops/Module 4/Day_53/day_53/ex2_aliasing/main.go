package main

import "fmt"

func main() {
	prices := []int{18500, 12000, 24000, 4500, 15500, 9500}
	fmt.Println("Initial prices:", prices)

	// Re-slicing shares the same underlying array, so mutating first3 mutates prices.
	first3 := prices[0:3]
	first3[0] = 99999
	fmt.Println("After mutating re-slice first3[0], prices:", prices)

	// Reset and copy into a slice allocated with make so the original stays independent.
	prices[0] = 18500
	copied := make([]int, len(prices))
	copy(copied, prices)
	copied[0] = 77777
	fmt.Println("After mutating copy, copied:", copied)
	fmt.Println("Original prices remains:", prices)

	// Remove element at index 2 using append.
	idx := 2
	prices = append(prices[:idx], prices[idx+1:]...)
	fmt.Println("After removing index 2, prices:", prices)
}
