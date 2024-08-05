package main

import (
	"github.com/01-edu/z01"
)

func print_itoa(nbr int) {
	var x int
	str := ""
	for nbr != 0 {
		x = nbr % 10
		x += 48
		str = string(rune(x)) + str
		nbr /= 10
	}
	for _, v := range str {
		z01.PrintRune(rune(v))
	}
}

type point struct {
	x int
	y int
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
