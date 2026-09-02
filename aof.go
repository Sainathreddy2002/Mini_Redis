package main

import (
	"bufio"
	"os"
	"strings"
)

func Append(cmd string) error {
	file, err := os.OpenFile("appendonly.aof", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, wrError := file.Write([]byte(cmd + "\n"))
	if wrError != nil {
		return wrError
	}
	return file.Close()
}

func Replay(store *Store) error {
	file, err := os.Open("appendonly.aof")
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		command, commandErr := ParseCommand(parts)
		if commandErr != nil {
			continue
		}
		ExecCommands(command, store)
	}
	return nil
}
