package menu

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("dish not found")

var SortFields = []string{"name", "price", "-price"}

type Query struct {
	Fasting *bool
	Sort    string
}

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
	Filter(q Query) ([]Dish, error)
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
	return s.Filter(Query{Sort: "name"})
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

func (s *MemoryStore) Filter(q Query) ([]Dish, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Dish, 0, len(s.dishes))
	for _, d := range s.dishes {
		if q.Fasting != nil && d.IsFasting != *q.Fasting {
			continue
		}
		out = append(out, d)
	}

	sortBy := q.Sort
	if sortBy == "" {
		sortBy = "name"
	}

	switch sortBy {
	case "price":
		sort.Slice(out, func(i, j int) bool {
			if out[i].PriceSantim == out[j].PriceSantim {
				return out[i].Name < out[j].Name
			}
			return out[i].PriceSantim < out[j].PriceSantim
		})
	case "-price":
		sort.Slice(out, func(i, j int) bool {
			if out[i].PriceSantim == out[j].PriceSantim {
				return out[i].Name < out[j].Name
			}
			return out[i].PriceSantim > out[j].PriceSantim
		})
	default:
		sort.Slice(out, func(i, j int) bool {
			return out[i].Name < out[j].Name
		})
	}

	return out, nil
}
