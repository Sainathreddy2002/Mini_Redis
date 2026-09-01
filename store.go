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

//private helpers

func (s *Store) set(key, value string) {
	s.db[key] = value
}

func (s *Store) get(key string) (string, error) {
	val, ok := s.db[key]
	if !ok {
		return "", errors.New("Key doesn't exist")
	}
	return val, nil
}

func (s *Store) delete(key string) {
	delete(s.db, key)
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set(key, value)
}

func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.get(key)
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.delete(key)
}
