package main

import (
	"log"
	"os"
)

func main() {
	port := ":6379"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	log.Println(os.Args)
	startServer(port)
}
