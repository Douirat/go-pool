package main

import (
	"os"
)

func main() {
	args := os.Args[1:]
	for i := 0; i < len(args)-1; i++ {
		if args[i] > args[i+1] {
			args[i], args[i+1] = args[i+1], args[i]
			i = 0
		}
	}

	for j := 0; j < len(args); j++ {
		os.Stdout.WriteString(args[j] + "\n")
	}
}
