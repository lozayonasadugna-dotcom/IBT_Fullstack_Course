package menu

import (
	"errors"
	"fmt"
	"sync"
)

var ErrNotFound = errors.New("dish not found")

type Dish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
	Note        string `json:"note,omitempty"`
}

type DishReader interface {
	All() ([]Dish, error)
	ByID(id string) (Dish, error)
}

type MemoryStore struct {
	mu     sync.RWMutex
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "ዶሮ ወጥ", PriceSantim: 18500, IsFasting: false},
			{ID: "d2", Name: "ሽሮ ወጥ", PriceSantim: 12000, IsFasting: true},
			{ID: "d3", Name: "ክትፎ", PriceSantim: 26000, IsFasting: false},
			{ID: "d4", Name: "በየአይነቱ", PriceSantim: 15500, IsFasting: true, Note: "fasting combo"},
			{ID: "d5", Name: "ጥብስ", PriceSantim: 24000, IsFasting: false},
			{ID: "d6", Name: "ፍርፍር", PriceSantim: 9500, IsFasting: true},
			{ID: "d7", Name: "Injera Basket", PriceSantim: 4500, IsFasting: true},
			{ID: "d8", Name: "Dulet", PriceSantim: 17500, IsFasting: false},
		},
	}
}

func (s *MemoryStore) All() ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Dish, len(s.dishes))
	copy(out, s.dishes)
	return out, nil
}

func (s *MemoryStore) ByID(id string) (Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, d := range s.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return Dish{}, fmt.Errorf("dish %q: %w", id, ErrNotFound)
}
