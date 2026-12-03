package main

import "fmt"

func main() {
	var count int
	var rating float64
	var note string
	var paid bool

	fmt.Printf("int: %v\n", count)
	fmt.Printf("float64: %v\n", rating)
	fmt.Printf("string: %q\n", note)
	fmt.Printf("bool: %v\n", paid)

	// A map declared with var has a zero value of nil.
	// Attempting to write to it (e.g., var m map[string]int; m["Bole"] = 3000) panics at runtime:
	// panic: assignment to entry in nil map
	fees := make(map[string]int)
	fees["Bole"] = 3000
	fmt.Printf("map after make: %+v\n", fees)
}
