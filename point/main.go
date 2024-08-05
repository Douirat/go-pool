package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func print_itoa(nbr int) {
	var x int
	var y int
	var arr []int
	for nbr != 0 {
		x = nbr % 10
		y = 48 + x
		arr = append(arr, y)
		nbr /= 10
	}
	for i := len(arr) - 1; i >= 0; i-- {
		z01.PrintRune(rune(arr[i]))
	}
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := point{}

	setPoint(&points)
	print_itoa(points.x)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	print_itoa(points.y)
	z01.PrintRune('\n')
}
