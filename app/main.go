package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// REPL loop
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			panic(err)
		}
		parseCommand(command)
	}
}

func parseCommand(input string) {
	command := strings.Fields(input)
	switch command[0] {
	case "exit":
		s, err := strconv.Atoi(command[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "exit: syntax error")
		}
		buildin_exit(s)
	case "echo":
		fmt.Fprintln(os.Stdout, strings.Join(command[1:], " "))
	default:
		fmt.Fprintln(os.Stdout, input[:len(input)-1]+": command not found")
	}

}

func buildin_exit(status int) {
	os.Exit(status)
}
