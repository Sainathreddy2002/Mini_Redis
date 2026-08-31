package main

import (
	"fmt"
	"net"
)

func startServer() {
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		panic(err)
	}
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
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			return
		}
		fmt.Println("Client sends his shit: ", string(buf[:n]))
		conn.Write(buf[:n])
	}
}
