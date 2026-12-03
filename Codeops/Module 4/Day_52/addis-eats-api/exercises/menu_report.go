package main

import "fmt"

const SantimPerBirr = 100

type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}

func main() {
	menu := []Dish{
		{Name: "ዶሮ ወጥ", PriceSantim: 18500, IsFasting: false},
		{Name: "ክትፎ", PriceSantim: 26000, IsFasting: false},
		{Name: "ሽሮ ወጥ", PriceSantim: 11000, IsFasting: true},
		{Name: "በየአይነቱ", PriceSantim: 15500, IsFasting: true},
		{Name: "ጥብስ", PriceSantim: 24000, IsFasting: false},
		{Name: "ፍርፍር", PriceSantim: 9500, IsFasting: true},
		{Name: "Injera Basket", PriceSantim: 4500, IsFasting: true},
		{Name: "Dulet", PriceSantim: 17500, IsFasting: false},
	}

	if len(menu) == 0 {
		fmt.Println("No dishes available.")
		return
	}

	cheapest := menu[0]
	mostExpensive := menu[0]
	sumSantim := 0
	fastingCount := 0
	nonFastingCount := 0

	fmt.Println("=== Addis Eats Menu Report ===")
	for _, dish := range menu {
		var label string
		switch dish.IsFasting {
		case true:
			label = "Fasting"
			fastingCount++
		case false:
			label = "Non-Fasting"
			nonFastingCount++
		}

		fmt.Printf("- %-15s | %.2f ETB | %s\n", dish.Name, float64(dish.PriceSantim)/float64(SantimPerBirr), label)

		if dish.PriceSantim < cheapest.PriceSantim {
			cheapest = dish
		}
		if dish.PriceSantim > mostExpensive.PriceSantim {
			mostExpensive = dish
		}
		sumSantim += dish.PriceSantim
	}

	avgSantim := sumSantim / len(menu)

	fmt.Println("--- Summary ---")
	fmt.Printf("Cheapest: %s (%.2f ETB)\n", cheapest.Name, float64(cheapest.PriceSantim)/float64(SantimPerBirr))
	fmt.Printf("Most Expensive: %s (%.2f ETB)\n", mostExpensive.Name, float64(mostExpensive.PriceSantim)/float64(SantimPerBirr))
	fmt.Printf("Average Price: %d santim (%.2f ETB)\n", avgSantim, float64(avgSantim)/float64(SantimPerBirr))
	fmt.Printf("Fasting: %d | Non-Fasting: %d\n", fastingCount, nonFastingCount)
}
