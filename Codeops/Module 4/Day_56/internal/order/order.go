package order

import (
	"errors"
	"fmt"
	"time"

	"github.com/lozayonasadugna-dotcoms/addis-eats-api/day_56/internal/menu"
)

var (
	ErrEmptyOrder   = errors.New("order has no items")
	ErrUnservedArea = errors.New("unserved delivery area")
	ErrNotFound     = errors.New("order not found")
)

type Order struct {
	ID          string      `json:"id"`
	Area        string      `json:"area"`
	Phone       string      `json:"phone"`
	Items       []menu.Dish `json:"items"`
	Status      Status      `json:"status"`
	TotalSantim int         `json:"total_santim"`
	PlacedAt    time.Time   `json:"placed_at"`
}

func New(area, phone string, items []menu.Dish) Order {
	copied := make([]menu.Dish, len(items))
	copy(copied, items)
	return Order{
		Area:   area,
		Phone:  phone,
		Items:  copied,
		Status: Placed,
	}
}

func deliveryFeeSantim(area string) (int, error) {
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
		return 0, fmt.Errorf("area %q: %w", area, ErrUnservedArea)
	}
}

func (o *Order) ComputeTotal() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	subtotal := 0
	for _, item := range o.Items {
		subtotal += item.PriceSantim
	}

	baseFee, err := deliveryFeeSantim(o.Area)
	if err != nil {
		return 0, err
	}

	serviceFee := int(float64(subtotal) * 0.05)
	deliveryFee := baseFee
	if subtotal >= 50000 {
		deliveryFee = 0
	}

	total := subtotal + serviceFee + deliveryFee
	o.TotalSantim = total
	return total, nil
}
