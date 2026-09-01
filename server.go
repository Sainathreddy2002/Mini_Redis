package main

import (
	"bufio"
	"fmt"
	"net"
)

func startServer() {
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		panic(err)
	}
	store := NewStore()
	defer listener.Close()
	fmt.Println("Server listening on :6379")
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}
		fmt.Println("Client connected", conn.RemoteAddr())

		// conn.Close()
		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		parts, err := ParseRESP(reader)
		if err != nil {
			fmt.Println(err)
			return
		}

		command, commandErr := ParseCommand(parts)
		if commandErr != nil {
			conn.Write([]byte("-ERR " + commandErr.Error() + "\r\n"))
			continue
		}

		switch command.Name {
		case "SET":
			store.Set(command.Args[0], command.Args[1])
			conn.Write([]byte("Set success\r\n"))
		case "GET":
			val, err := store.Get(command.Args[0])
			if err != nil {
				conn.Write([]byte("-ERR no such key\r\n"))
			} else {
				conn.Write([]byte(val + "\r\n"))
			}
		case "DELETE":
			store.Delete(command.Args[0])
			conn.Write([]byte("Delete success\r\n"))
		}
		fmt.Println("Client sends his shit: ", parts)
	}
}
