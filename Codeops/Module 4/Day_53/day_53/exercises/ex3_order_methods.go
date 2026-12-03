package main

import "fmt"

type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}

type Order struct {
	ID    int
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

func RunOrderMethods() {
	fmt.Println("\n=== Exercise 3: Order Struct & Methods ===")
	order := Order{ID: 101, Area: "Bole"}
	fmt.Println("Item count before AddItem:", len(order.Items))

	order.AddItem(Dish{Name: "ዶሮ ወጥ", PriceSantim: 18500, IsFasting: false})
	order.AddItem(Dish{Name: "ሽሮ ወጥ", PriceSantim: 11000, IsFasting: true})
	fmt.Println("Item count after AddItem:", len(order.Items))

	total, err := order.TotalSantim()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Subtotal: %d santim | Total: %d santim\n", order.SubtotalSantim(), total)
}
