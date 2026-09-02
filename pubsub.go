package main

import (
	"net"
	"sync"
)

type PubSub struct {
	mu       sync.Mutex
	channels map[string][]net.Conn
}

func NewPubSub() *PubSub {
	return &PubSub{
		channels: make(map[string][]net.Conn),
	}
}

func (ps *PubSub) Subscribe(channel string, conn net.Conn) string {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	connections, ok := ps.channels[channel]
	if !ok {
		ps.channels[channel] = []net.Conn{conn}
		return "Created new Channel"
	}
	connections = append(connections, conn)
	ps.channels[channel] = connections
	return "Subscribed"
}

func (ps *PubSub) Publish(channel string, conn net.Conn, msg string) int {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	connections, ok := ps.channels[channel]
	if !ok {
		return 0
	}
	for i := range connections {
		connections[i].Write([]byte(msg))
	}
	return len(connections)
}
