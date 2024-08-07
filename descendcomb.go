package piscine

import "fmt"

func DescendComb() {
	for i := 99; i >= 10; i-- {
		for j := i - 1; j >= 10; j-- {
			fmt.Printf("%02d %02d", i, j)
			if i != 11 || j != 11 {
				fmt.Print(", ")
			}
		}
	}
}
