package main

import (
	"errors"
	"fmt"
)

var ErrUnservedArea = errors.New("unserved delivery area")

type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}

type Order struct {
	Items []Dish
	Area  string
}

func (o *Order) AddItem(d Dish) {
	o.Items = append(o.Items, d)
}

func (o Order) SubtotalSantim() int {
	total := 0
	for _, item := range o.Items {
		total += item.PriceSantim
	}
	return total
}

func deliveryFee(area string) (int, error) {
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

func (o Order) TotalSantim() (int, error) {
	subtotal := o.SubtotalSantim()
	serviceFee := int(float64(subtotal) * 0.05)

	baseFee, err := deliveryFee(o.Area)
	if err != nil {
		return 0, err
	}

	delivery := baseFee
	if subtotal >= 50000 {
		delivery = 0
	}

	return subtotal + serviceFee + delivery, nil
}

func main() {
	order := Order{Area: "Bole"}
	fmt.Println("Item count before AddItem:", len(order.Items))

	order.AddItem(Dish{Name: "ዶሮ ወጥ", PriceSantim: 18500, IsFasting: false})
	order.AddItem(Dish{Name: "ሽሮ ወጥ", PriceSantim: 11000, IsFasting: true})
	fmt.Println("Item count after AddItem:", len(order.Items))

	subtotal := order.SubtotalSantim()
	total, err := order.TotalSantim()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Subtotal: %d santim | Total: %d santim\n", subtotal, total)
}
