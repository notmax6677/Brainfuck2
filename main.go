package main

import (
	"bf2/src"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No script given.") // print no file provided error message
		os.Exit(1)
	}

	// get second argument, which is the string
	script := os.Args[1]

	// if the first argument is "help"
	if script == "help" {
		src.Help()
	} else {
		// brainfuck it
		src.Brainfuck(script)
	}
}
