package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var buildinCommand = []string{
	"exit",
	"echo",
	"type",
	"pwd",
}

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
	case "type":
		buildinType(command[1])
	case "pwd":
		buildinPwd()
	default:
		execCommand(command[0], command[1:])
	}

}

func buildinPwd() {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	fmt.Fprintln(os.Stdout, dir)
}

func execCommand(cmd string, arg []string) {
	c := exec.Command(cmd, arg...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	err := c.Run()
	if err != nil {
		fmt.Fprintln(os.Stdout, cmd+": command not found")
	}

}

func buildinType(argv string) {
	if slices.Contains(buildinCommand, argv) {
		fmt.Fprintln(os.Stdout, argv+" is a shell builtin")
		// TODO: executable files
	} else if p, err := findExecAbsPath(argv); err == nil {
		fmt.Fprintf(os.Stdout, "%v is %v\n", argv, p)
	} else {
		fmt.Fprintln(os.Stdout, argv+": not found")
	}
}

func findExecAbsPath(argv string) (string, error) {
	path := strings.FieldsFunc(os.Getenv("PATH"), func(r rune) bool {
		if r == os.PathListSeparator {
			return true
		} else {
			return false
		}
	})
	var absPath string
	for _, dir := range path {
		candidate := filepath.Join(dir, argv)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode().Perm()&0111 != 0 {
			absPath = candidate
			break
		}
	}
	if absPath == "" {
		return absPath, os.ErrNotExist
	} else {
		return absPath, nil
	}
}

func buildin_exit(status int) {
	os.Exit(status)
}
