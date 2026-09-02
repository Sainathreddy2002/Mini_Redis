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

func (ps *PubSub) Subscribe(channel string, conn net.Conn) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	connections, ok := ps.channels[channel]
	if !ok {
		ps.channels[channel] = []net.Conn{conn}
	}
	connections = append(connections, conn)
	ps.channels[channel] = connections
}

func (ps *PubSub) Publish(channel string, conn net.Conn, msg string) int {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	connections, ok := ps.channels[channel]
	if !ok {
		return 0
	}
	for i := range connections {
		connections[i].Write(ArrayResponse([][]byte{BulkString("message"), BulkString(channel), BulkString(msg)}))
	}
	return len(connections)
}
