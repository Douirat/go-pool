package main

import (
	"os"
)

func main() {
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		for j := i + 1; j < len(args); j++ {
			if args[i] > args[j] {
				args[i], args[j] = args[j], args[i]
			}
		}
	}
	for _, arg := range args {
		os.Stdout.WriteString(arg + "\n")
	}
}
