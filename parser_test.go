package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestParseCommandSETGET(t *testing.T) {
	cmd, err := ParseCommand([]string{"SET", "a", "b"})
	if err != nil || cmd.Name != "SET" || len(cmd.Args) != 2 {
		t.Fatalf("SET: %+v, %v", cmd, err)
	}

	cmd, err = ParseCommand([]string{"GET", "a"})
	if err != nil || cmd.Name != "GET" || len(cmd.Args) != 1 {
		t.Fatalf("GET: %+v, %v", cmd, err)
	}
}

func TestParseCommandWrongArity(t *testing.T) {
	if _, err := ParseCommand([]string{"GET"}); err == nil {
		t.Fatal("expected arity error for GET")
	}
	if _, err := ParseCommand([]string{"PUBLISH", "ch"}); err == nil {
		t.Fatal("expected arity error for PUBLISH")
	}
}

func TestParseRESP(t *testing.T) {
	input := "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nvalue\r\n"
	parts, err := ParseRESP(bufio.NewReader(strings.NewReader(input)))
	if err != nil {
		t.Fatalf("ParseRESP: %v", err)
	}
	want := []string{"SET", "key", "value"}
	if len(parts) != len(want) {
		t.Fatalf("len: got %v, want %v", parts, want)
	}
	for i := range want {
		if parts[i] != want[i] {
			t.Fatalf("parts[%d]=%q, want %q", i, parts[i], want[i])
		}
	}
}
