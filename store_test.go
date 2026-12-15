package main

import (
	"testing"
	"time"
)

func TestStoreSetGetDelete(t *testing.T) {
	s := NewStore()
	s.Set("k", "v")

	got, err := s.Get("k")
	if err != nil || got != "v" {
		t.Fatalf("Get: got %q, %v", got, err)
	}

	s.Delete("k")
	if _, err := s.Get("k"); err == nil {
		t.Fatal("expected missing key after Delete")
	}
}

func TestStoreIncr(t *testing.T) {
	s := NewStore()

	v, err := s.Incr("n")
	if err != nil || v != "1" {
		t.Fatalf("Incr missing key: got %q, %v", v, err)
	}
	v, err = s.Incr("n")
	if err != nil || v != "2" {
		t.Fatalf("Incr existing key: got %q, %v", v, err)
	}
}

func TestStoreExpireAndTTL(t *testing.T) {
	s := NewStore()
	s.Set("k", "v")

	if _, err := s.Expire("k", "1"); err != nil {
		t.Fatalf("Expire: %v", err)
	}

	ttl, err := s.GetTTL("k")
	if err != nil || ttl < 0 || ttl > 1 {
		t.Fatalf("TTL: got %d, %v", ttl, err)
	}

	time.Sleep(1100 * time.Millisecond)
	if _, err := s.Get("k"); err == nil {
		t.Fatal("expected key to expire")
	}
}
