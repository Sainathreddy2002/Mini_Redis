package main

import (
	"errors"
	"sync"
)

type Store struct {
	mu sync.RWMutex
	db map[string]string
}

func NewStore() *Store {
	return &Store{
		db: make(map[string]string),
	}
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.db[key] = value
}

func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.db[key]
	if !ok {
		return "", errors.New("Key doesn't exist")
	}
	return val, nil
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.db, key)
}
