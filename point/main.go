package main

import "os"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func print_itoa(x int) {
	var buf [20]byte
	i := 19
	for x > 0 {
		buf[i] = byte(x%10 + '0')
		x /= 10
		i--
	}
	os.Stdout.Write(buf[i:])
}

func main() {
	points := point{}

	setPoint(&points)

	os.Stdout.Write([]byte("x = "))
	print_itoa(points.x)
	os.Stdout.Write([]byte(", y = "))
	print_itoa(points.y)
	os.Stdout.Write([]byte("\n"))
}
