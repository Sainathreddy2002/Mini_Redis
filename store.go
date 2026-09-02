package main

import (
	"errors"
	"strconv"
	"sync"
	"time"
)

type DbValue struct {
	value     string
	expiresAt time.Time
}

type Store struct {
	mu sync.RWMutex
	db map[string]DbValue
}

func NewStore() *Store {
	return &Store{
		db: make(map[string]DbValue),
	}
}

//private helpers

func (s *Store) set(key, value string) {
	s.db[key] = DbValue{value: value}
}

func (s *Store) get(key string) (string, error) {
	val, ok := s.db[key]
	if !ok {
		return "", errors.New("Key doesn't exist")
	}
	if !val.expiresAt.IsZero() && time.Now().After(val.expiresAt) {
		s.delete(key)
		return "", errors.New("Key expired")
	}
	return val.value, nil
}

func (s *Store) delete(key string) {
	delete(s.db, key)
}

func (s *Store) incr(key string) (string, error) {
	val, err := s.get(key)
	if err != nil {
		s.set(key, "1")
		return "1", nil
	}

	intVal, intErr := strconv.Atoi(val)
	if intErr != nil {
		return "", errors.New("Unable to convert")
	}
	intVal = intVal + 1
	finalStr := strconv.Itoa(intVal)
	s.set(key, finalStr)
	return finalStr, nil
}

func (s *Store) expire(key string, expTime string) (string, error) {
	timeVal, err := strconv.Atoi(expTime)
	if err != nil {
		return "", err
	}
	value, valErr := s.get(key)
	if valErr != nil {
		return "", valErr
	}
	s.db[key] = DbValue{value: value, expiresAt: time.Now().Add(time.Duration(timeVal) * time.Second)}
	return "Ok", nil
}

func (s *Store) sweepExpired() {
	var expiredKeys []string
	for key, value := range s.db {
		if !value.expiresAt.IsZero() && time.Now().After(value.expiresAt) {
			expiredKeys = append(expiredKeys, key)
		}
	}
	for i := range expiredKeys {
		delete(s.db, expiredKeys[i])
	}
}

func (s *Store) getTTL(key string) (int, error) {
	val, ok := s.db[key]
	if !ok {
		return -2, nil
	}
	if val.expiresAt.IsZero() {
		return -1, nil
	}
	if time.Now().After(val.expiresAt) {
		s.delete(key)
		return -2, nil
	}
	diff := time.Until(val.expiresAt)
	seconds := int(diff.Seconds())
	return seconds, nil
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set(key, value)
}

func (s *Store) Get(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.get(key)
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.delete(key)
}

func (s *Store) Incr(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.incr(key)
}

func (s *Store) Expire(key string, expTime string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.expire(key, expTime)
}

func (s *Store) SweepExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sweepExpired()
}

func (s *Store) GetTTL(key string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.getTTL(key)
}
