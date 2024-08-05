package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// Check the number of arguments
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	} else if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
		return
	}

	// Open the file
	fileName := os.Args[1]
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Wrong Filename")
		return
	}
	defer file.Close()

	// Copy file content to standard output
	_, err = io.Copy(os.Stdout, file)
	if err != nil {
		fmt.Println("Error reading file:", err)
	}
}
