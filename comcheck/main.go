package main

import (
	"fmt"
	"os"
)

func comeCheck(s []string) {
	if len(s) == 0 {
		return
	}
	for _, val := range s {
		if val == "01" || val == "galaxy" || val == "galaxy 01" {
			fmt.Println("Alert!!!")
			break
		}
	}
}

func main() {
	argumets := os.Args[1:]
	comeCheck(argumets)
}
