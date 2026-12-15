// Package store provides a thread-safe in-memory item store.
package store

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("item not found")

type Item struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Store struct {
	mu     sync.RWMutex
	items  map[int64]Item
	nextID int64
}

func New() *Store {
	return &Store{items: make(map[int64]Item), nextID: 1}
}

func (s *Store) Create(it Item) Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	it.ID = s.nextID
	it.CreatedAt, it.UpdatedAt = now, now
	s.items[it.ID] = it
	s.nextID++
	return it
}

func (s *Store) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) Get(id int64) (Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	if !ok {
		return Item{}, ErrNotFound
	}
	return it, nil
}

func (s *Store) Update(id int64, in Item) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[id]
	if !ok {
		return Item{}, ErrNotFound
	}
	it.Name, it.Description, it.Price = in.Name, in.Description, in.Price
	it.UpdatedAt = time.Now().UTC()
	s.items[id] = it
	return it, nil
}

func (s *Store) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}
