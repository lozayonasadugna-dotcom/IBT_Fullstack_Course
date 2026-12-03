package main

import "fmt"

func main() {
	dishes := []string{
		"ዶሮ ወጥ",
		"ክትፎ",
		"ሽሮ ወጥ",
		"ጥብስ",
		"Special Tibs",
	}

	// len(s) returns the byte count in UTF-8 (Amharic characters usually take 3 bytes each),
	// whereas len([]rune(s)) returns the number of Unicode characters (runes).
	for _, dish := range dishes {
		runeCount := len([]rune(dish))
		fits20 := runeCount <= 20
		fmt.Printf("Dish: %s | Bytes: %d | Runes: %d | Fits 20 chars: %v\n", dish, len(dish), runeCount, fits20)
	}
}
