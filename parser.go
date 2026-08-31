package main

import (
	"errors"
	"strings"
)

type Command struct {
	Name string
	Args []string
}

func ParseCommand(line string) (Command, error) {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return Command{}, errors.New("Empty command")
	}
	switch parts[0] {
	case "GET":
		if len(parts) != 2 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "SET":
		if len(parts) != 3 {
			return Command{}, errors.New("Wrong Number of arguments")
		}
	case "DELETE":
		if len(parts) != 2 {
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
