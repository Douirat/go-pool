package piscine

import "fmt"

// Declare a function that prints a number:
func PrintNbr(i int) {
	fmt.Printf("%d", i)
}

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
	fmt.Println()
}
