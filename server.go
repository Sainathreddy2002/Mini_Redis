package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func startServer(port string) {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		panic(err)
	}
	store := NewStore()
	pubsub := NewPubSub()

	Replay(store)

	//Go routine to sweep expired items
	go StartSweeper(store)

	defer listener.Close()
	fmt.Println("Server listening on " + port)
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}
		fmt.Println("Client connected", conn.RemoteAddr())

		// conn.Close()
		go handleConnection(conn, store, pubsub)
	}
}

func StartSweeper(s *Store) {
	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		s.SweepExpired()
	}
}

func handleConnection(conn net.Conn, store *Store, pubsub *PubSub) {
	defer conn.Close()
	allowed := map[string]bool{
		"SET": true, "INCR": true, "DELETE": true, "EXPIRE": true,
	}
	inTransaction := false
	queue := []Command{}
	responseQueue := [][]byte{}
	reader := bufio.NewReader(conn)
	for {
		parts, err := ParseRESP(reader)
		if err != nil {
			fmt.Println(err)
			return
		}
		command, commandErr := ParseCommand(parts)
		if commandErr != nil {
			conn.Write(SimpleStringError(commandErr.Error()))
			continue
		}

		//Pub and Sub
		if command.Name == "SUBSCRIBE" {
			pubsub.Subscribe(command.Args[0], conn)
			conn.Write(ArrayResponse([][]byte{BulkString("subscribe"), BulkString(command.Args[0]), IntegerResponse(1)}))
			continue
		}
		if command.Name == "PUBLISH" {
			msg := pubsub.Publish(command.Args[0], conn, command.Args[1])
			conn.Write(IntegerResponse(msg))
			continue
		}

		if command.Name == "MULTI" {
			inTransaction = true
			conn.Write(SimpleStringSuccess("OK"))
			continue
		}
		if command.Name == "DISCARD" {
			if !inTransaction {
				conn.Write(SimpleStringError("ERR DISCARD without MULTI"))
				continue
			}
			inTransaction = false
			queue = []Command{}
			responseQueue = [][]byte{}
			conn.Write(SimpleStringSuccess("OK"))
			continue
		}

		if command.Name == "EXEC" {

			if !inTransaction {
				conn.Write(SimpleStringError("ERR EXEC without MULTI"))
				continue
			}
			//Lock
			store.mu.Lock()

			for i := 0; i < len(queue); i++ {
				responseQueue = append(responseQueue, ExecCommandsLocked(queue[i], store))
				Append(queue[i].Name + " " + strings.Join(queue[i].Args, " "))
			}

			//Unlock
			store.mu.Unlock()

			conn.Write(ArrayResponse(responseQueue))
			responseQueue = [][]byte{}
			queue = []Command{}
			inTransaction = false

			continue
		}

		if inTransaction {
			queue = append(queue, command)
			conn.Write(SimpleStringSuccess("QUEUED"))
			continue
		}
		conn.Write(ExecCommands(command, store))
		if allowed[command.Name] {
			Append(strings.Join(parts, " "))
		}
		fmt.Println("Client sends his shit: ", parts)
	}
}

func ExecCommands(command Command, store *Store) []byte {
	switch command.Name {
	case "SET":
		if len(command.Args) > 2 {
			store.Set(command.Args[0], command.Args[1])
			store.Expire(command.Args[0], command.Args[3])
			return SimpleStringSuccess("Set with Expire success")
		}
		store.Set(command.Args[0], command.Args[1])
		return SimpleStringSuccess("Set success")
	case "GET":
		val, err := store.Get(command.Args[0])
		if err != nil {
			return NullBulkString()
		} else {
			return BulkString(val)
		}
	case "DELETE":
		store.Delete(command.Args[0])
		return SimpleStringSuccess("Delete successful")
	case "EXEC":
		return SimpleStringError("ERR Discard without MULTI")
	case "DISCARD":
		return SimpleStringError("ERR Discard without MULTI")
	case "INCR":
		val, err := store.Incr(command.Args[0])
		if err != nil {
			return NullBulkString()
		} else {
			return BulkString(val)
		}
	case "EXPIRE":
		ok, err := store.Expire(command.Args[0], command.Args[1])
		if err != nil {
			return SimpleStringError(err.Error())
		} else {
			return SimpleStringSuccess(ok)
		}
	case "TTL":
		val, err := store.GetTTL(command.Args[0])
		if err != nil {
			return SimpleStringError(err.Error())
		}
		return IntegerResponse(val)
	default:
		return SimpleStringSuccess("")
	}
}

func ExecCommandsLocked(command Command, store *Store) []byte {
	switch command.Name {
	case "SET":
		if len(command.Args) > 2 {
			store.Set(command.Args[0], command.Args[1])
			store.expire(command.Args[0], command.Args[3])
			return SimpleStringSuccess("Set with Expire success")
		}
		store.set(command.Args[0], command.Args[1])
		return SimpleStringSuccess("Set success")
	case "GET":
		val, err := store.get(command.Args[0])
		if err != nil {
			return NullBulkString()
		} else {
			return BulkString(val)
		}
	case "DELETE":
		store.delete(command.Args[0])
		return SimpleStringSuccess("Delete successful")
	case "EXEC":
		return SimpleStringError("ERR Discard without MULTI")
	case "DISCARD":
		return SimpleStringError("ERR Discard without MULTI")
	case "INCR":
		val, err := store.incr(command.Args[0])
		if err != nil {
			return NullBulkString()
		} else {
			return BulkString(val)
		}
	case "EXPIRE":
		ok, err := store.expire(command.Args[0], command.Args[1])
		if err != nil {
			return SimpleStringError(err.Error())
		} else {
			return SimpleStringSuccess(ok)
		}
	case "TTL":
		val, err := store.getTTL(command.Args[0])
		if err != nil {
			return SimpleStringError(err.Error())
		}
		return IntegerResponse(val)
	default:
		return SimpleStringSuccess("")
	}
}
