package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// REPL loop
	for {
		fmt.Fprint(os.Stdout, "$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			panic(err)
		}
		fmt.Fprintln(os.Stdout, command[:len(command)-1]+": command not found")
	}

}
