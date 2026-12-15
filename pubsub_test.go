package main

import (
	"net"
	"testing"
)

func TestSubscribeFirstSubscriberOnce(t *testing.T) {
	ps := NewPubSub()
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()

	ps.Subscribe("news", server)

	if got := len(ps.channels["news"]); got != 1 {
		t.Fatalf("first subscriber should be registered once, got %d", got)
	}
}

func TestSubscribeSecondSubscriber(t *testing.T) {
	ps := NewPubSub()
	c1, s1 := net.Pipe()
	c2, s2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()
	defer s1.Close()
	defer s2.Close()

	ps.Subscribe("news", s1)
	ps.Subscribe("news", s2)

	if got := len(ps.channels["news"]); got != 2 {
		t.Fatalf("expected 2 subscribers, got %d", got)
	}
}
