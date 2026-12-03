package main

import (
	"fmt"
	"sort"
)

func printSortedGroup(title string, names []string) {
	sorted := make([]string, len(names))
	copy(sorted, names)
	sort.Strings(sorted)

	fmt.Printf("--- %s ---\n", title)
	for _, name := range sorted {
		fmt.Println("-", name)
	}
}

func RunSortedReport() {
	fmt.Println("\n=== Exercise 5: Sorted Fasting/Non-Fasting Report ===")
	dishes := []Dish{
		{Name: "ዶሮ ወጥ", PriceSantim: 18500, IsFasting: false},
		{Name: "ሽሮ ወጥ", PriceSantim: 11000, IsFasting: true},
		{Name: "ክትፎ", PriceSantim: 26000, IsFasting: false},
		{Name: "በየአይነቱ", PriceSantim: 15500, IsFasting: true},
		{Name: "ጥብስ", PriceSantim: 24000, IsFasting: false},
		{Name: "ፍርፍር", PriceSantim: 9500, IsFasting: true},
		{Name: "Injera Basket", PriceSantim: 4500, IsFasting: true},
		{Name: "Dulet", PriceSantim: 17500, IsFasting: false},
	}

	grouped := make(map[bool][]string)
	for _, d := range dishes {
		grouped[d.IsFasting] = append(grouped[d.IsFasting], d.Name)
	}

	printSortedGroup("Fasting Dishes", grouped[true])
	printSortedGroup("Non-Fasting Dishes", grouped[false])
}
