package main

import (
	"errors"
	"fmt"
)

var (
	ErrEmptyOrder   = errors.New("order has no items")
	ErrUnservedArea = errors.New("unserved delivery area")
)

type Dish struct {
	Name        string
	PriceSantim int
}

type Order struct {
	ID    int
	Items []Dish
	Area  string
}

func lookupAreaFee(area string) (int, error) {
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
		return 0, fmt.Errorf("area lookup for %q: %w", area, ErrUnservedArea)
	}
}

func (o Order) TotalSantim() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	subtotal := 0
	for _, item := range o.Items {
		subtotal += item.PriceSantim
	}

	fee, err := lookupAreaFee(o.Area)
	if err != nil {
		return 0, fmt.Errorf("order %d total: %w", o.ID, err)
	}

	serviceFee := int(float64(subtotal) * 0.05)
	if subtotal >= 50000 {
		fee = 0
	}

	return subtotal + serviceFee + fee, nil
}

func checkOrder(o Order) {
	total, err := o.TotalSantim()
	if err != nil {
		if errors.Is(err, ErrEmptyOrder) {
			fmt.Printf("Order %d rejected: cannot calculate total for an empty order.\n", o.ID)
			return
		}
		if errors.Is(err, ErrUnservedArea) {
			fmt.Printf("Order %d rejected: delivery area %q is outside service zones.\n", o.ID, o.Area)
			return
		}
		fmt.Printf("Order %d failed unexpectedly: %v\n", o.ID, err)
		return
	}
	fmt.Printf("Order %d valid total: %d santim\n", o.ID, total)
}

func main() {
	checkOrder(Order{ID: 1, Items: []Dish{{Name: "ክትፎ", PriceSantim: 26000}}, Area: "Bole"})
	checkOrder(Order{ID: 2, Items: nil, Area: "Bole"})
	checkOrder(Order{ID: 3, Items: []Dish{{Name: "ሽሮ ወጥ", PriceSantim: 11000}}, Area: "Ayat"})
}
