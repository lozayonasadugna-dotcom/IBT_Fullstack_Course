package menu

import (
	"fmt"
	"sync"
)

type memoryStore struct {
	mu     sync.RWMutex
	dishes []Dish
}

func NewMemoryStore() *memoryStore {
	return &memoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "ዶሮ ወጥ", PriceSantim: 18500, IsFasting: false, InternalTag: "cost-1"},
			{ID: "d2", Name: "ክትፎ", PriceSantim: 26000, IsFasting: false, InternalTag: "cost-2"},
			{ID: "d3", Name: "ሽሮ ወጥ", PriceSantim: 11000, IsFasting: true, InternalTag: "cost-3"},
			{ID: "d4", Name: "በየአይነቱ", PriceSantim: 15500, IsFasting: true, Note: "popular fasting platter", InternalTag: "cost-4"},
			{ID: "d5", Name: "ጥብስ", PriceSantim: 24000, IsFasting: false, InternalTag: "cost-5"},
			{ID: "d6", Name: "ፍርፍር", PriceSantim: 9500, IsFasting: true, InternalTag: "cost-6"},
			{ID: "d7", Name: "Injera Basket", PriceSantim: 4500, IsFasting: true, InternalTag: "cost-7"},
			{ID: "d8", Name: "Dulet", PriceSantim: 17500, IsFasting: false, InternalTag: "cost-8"},
		},
	}
}

func (s *memoryStore) All() ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Dish, len(s.dishes))
	copy(out, s.dishes)
	return out, nil
}

func (s *memoryStore) ByID(id string) (Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, d := range s.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return Dish{}, fmt.Errorf("lookup dish %q: %w", id, ErrNotFound)
}
