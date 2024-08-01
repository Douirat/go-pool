package main

import (
	"os"
)

func main() {
	args := os.Args[0]
	for i := len(args) - 1; i >= 0; i-- {
		if args[i] == '/' {
			args = args[i+1:]
			break
		}
	}
	os.Stdout.WriteString(args + "\n")
}
