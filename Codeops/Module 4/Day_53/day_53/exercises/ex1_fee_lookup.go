package main

import (
	"errors"
	"fmt"
)

var ErrUnservedArea = errors.New("unserved delivery area")

func feeBySwitch(area string) (int, error) {
	switch area {
	case "Bole":
		return 3000, nil
	case "Kazanchis":
		return 3500, nil
	case "Piassa":
		return 4000, nil
	case "Megenagna":
		return 4500, nil
	default:
		return 0, fmt.Errorf("%w: %q", ErrUnservedArea, area)
	}
}

func feeByMap(area string) (int, error) {
	fees := map[string]int{
		"Bole":      3000,
		"Kazanchis": 3500,
		"Piassa":    4000,
		"Megenagna": 4500,
	}
	fee, ok := fees[area]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnservedArea, area)
	}
	return fee, nil
}

// Keep the map + comma-ok lookup because adding or changing area fees is data-driven
// and avoids growing a long switch block across handlers.
func RunFeeLookup() {
	fmt.Println("=== Exercise 1: Fee Lookup Two Ways ===")
	areas := []string{"Bole", "Kazanchis", "Piassa", "Megenagna", "Ayat"}
	for _, area := range areas {
		f1, err1 := feeBySwitch(area)
		f2, err2 := feeByMap(area)
		fmt.Printf("Area: %-10s | switch: (%d, %v) | map: (%d, %v)\n", area, f1, err1, f2, err2)
	}
}
