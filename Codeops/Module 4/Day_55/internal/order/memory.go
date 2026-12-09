package order

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Store interface {
	Create(o *Order) error
}

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders: make(map[string]*Order),
	}
}

// A sequential integer counter would leak order volume and allow IDOR enumeration
// (guessing /orders/2 after seeing /orders/1); crypto/rand generates unguessable IDs.
func newID() (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "o-" + hex.EncodeToString(b[:]), nil
}

func (s *MemoryStore) Create(o *Order) error {
	id, err := newID()
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	o.ID = id
	o.PlacedAt = time.Now().UTC()
	s.orders[o.ID] = o
	return nil
}
