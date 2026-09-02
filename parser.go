package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Command struct {
	Name string
	Args []string
}

func ParseCommand(parts []string) (Command, error) {
	if len(parts) == 0 {
		return Command{}, errors.New("Empty command")
	}
	switch parts[0] {
	case "GET":
		if len(parts) != 2 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "SET":
		if (len(parts) == 5 && parts[3] == "EX") || len(parts) == 3 {
			return Command{Name: parts[0], Args: parts[1:]}, nil
		} else {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "DELETE":
		if len(parts) != 2 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "MULTI":
		if len(parts) != 1 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "EXEC":
		if len(parts) != 1 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "DISCARD":
		if len(parts) != 1 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "INCR":
		if len(parts) != 2 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "EXPIRE":
		if len(parts) != 3 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "TTL":
		if len(parts) != 2 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "SUBSCRIBE":
		if len(parts) != 2 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "PUBLISH":
		if len(parts) != 3 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	default:
		return Command{}, errors.New("Invalid Command")
	}
	return Command{
		Name: parts[0],
		Args: parts[1:],
	}, nil
}

func ParseRESP(reader *bufio.Reader) ([]string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSpace(line)
	if len(line) == 0 || line[0] != '*' {
		return nil, errors.New("Expected array")
	}
	count, countErr := strconv.Atoi(line[1:])
	if countErr != nil {
		return nil, countErr
	}
	fmt.Println("Count is ", count)
	commandArr := make([]string, 0, count)
	for range count {
		lengthLine, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		lengthLine = strings.TrimSpace(lengthLine)
		if len(lengthLine) == 0 {
			return nil, errors.New("Zero length bish")
		}
		if lengthLine[0] != '$' {
			return nil, errors.New("expected bulk string")
		}
		length, lenErr := strconv.Atoi(lengthLine[1:])
		if lenErr != nil {
			return nil, lenErr
		}
		fmt.Println("Length of string: ", length)
		buf := make([]byte, length)
		_, readErr := io.ReadFull(reader, buf)
		if readErr != nil {
			return nil, readErr
		}
		value := string(buf)
		fmt.Println("String : ", value)
		terminator := make([]byte, 2)
		_, terminatorErr := io.ReadFull(reader, terminator)
		if terminatorErr != nil {
			return nil, terminatorErr
		}
		if string(terminator) != "\r\n" {
			return nil, errors.New("Invalid terminator")
		}
		commandArr = append(commandArr, value)
	}
	return commandArr, nil
}

func SimpleStringSuccess(msg string) []byte {
	return []byte("+" + msg + "\r\n")
}

func SimpleStringError(msg string) []byte {
	return []byte("-" + msg + "\r\n")
}

func BulkString(msg string) []byte {
	return []byte("$" + strconv.Itoa(len(msg)) + "\r\n" + msg + "\r\n")
}

func NullBulkString() []byte {
	return []byte("$-1\r\n")
}

func ArrayResponse(responseQueue [][]byte) []byte {
	prefix := []byte("*" + strconv.Itoa(len(responseQueue)) + "\r\n")
	return append(prefix, bytes.Join(responseQueue, []byte(""))...)
}

func IntegerResponse(num int) []byte {
	return []byte(":" + strconv.Itoa(num) + "\r\n")
}
