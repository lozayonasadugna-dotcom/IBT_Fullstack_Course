package main

import "fmt"

func main() {
	areas := []string{"Bole", "Kazanchis", "Piassa", "Megenagna", "Ayat"}
	subtotals := []int{10000, 30000, 60000}

	for _, area := range areas {
		for _, subtotal := range subtotals {
			var baseFee int
			switch area {
			case "Bole":
				baseFee = 3000
			case "Kazanchis":
				baseFee = 3500
			case "Piassa":
				baseFee = 4000
			case "Megenagna":
				baseFee = 4500
			default:
				baseFee = 5000
			}

			fee := baseFee
			if subtotal >= 50000 {
				fee = 0
			}

			grandTotal := subtotal + fee
			fmt.Printf("Area: %-10s | Subtotal: %6d | Fee: %4d | Grand Total: %6d\n", area, subtotal, fee, grandTotal)
		}
	}
}
