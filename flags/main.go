package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	var insertValue string
	var ordered bool
	var insertValueSlice []rune
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if len(arg) > 9 && arg[:9] == "--insert=" {
			insertValue = arg[9:]
		} else if len(arg) > 3 && arg[:3] == "-i=" {
			insertValue = arg[3:]
		} else if len(arg) >= 7 && arg[:7] == "--order" || len(arg) >= 2 && arg[:2] == "-o" {
			ordered = true
		} else if len(arg) == 6 && arg[:6] == "--help" || len(arg) == 2 && arg[:2] == "-h" {
			fmt.Printf("--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n")
			fmt.Printf("--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.")
		} else {
			insertValue = arg + insertValue
		}
	}
	if len(os.Args) < 2 {
		fmt.Printf("--insert\n  -i\n\t This flag inserts the string into the string passed as argument.\n")
		fmt.Printf("--order\n  -o\n\t This flag will behave like a boolean, if it is called it will order the argument.")
	}
	if ordered {
		insertValueSlice = Sort(insertValue)
	} else {
		insertValueSlice = []rune(insertValue)
	}
	for _, ch := range insertValueSlice {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}

func Sort(str string) []rune {
	table := []rune(str)
	n := len(table)
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			if table[j] > table[j+1] {
				table[j], table[j+1] = table[j+1], table[j]
			}
		}
	}
	return table
}
