package main

import "fmt"

func main() {
	subtotalSantim := 68500
	serviceFeeSantim := int(float64(subtotalSantim) * 0.05)
	deliveryFeeSantim := 3000
	grandTotalSantim := subtotalSantim + serviceFeeSantim + deliveryFeeSantim

	fmt.Printf("Subtotal: %.2f ETB\n", float64(subtotalSantim)/100)
	fmt.Printf("Service Fee: %.2f ETB\n", float64(serviceFeeSantim)/100)
	fmt.Printf("Delivery Fee: %.2f ETB\n", float64(deliveryFeeSantim)/100)
	fmt.Printf("Grand Total: %.2f ETB\n", float64(grandTotalSantim)/100)
}
