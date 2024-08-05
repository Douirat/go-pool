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

func printInt(x int) {
	if x == 0 {
		os.Stdout.WriteString("0")
		return
	}
	if x < 0 {
		os.Stdout.WriteString("-")
		x = -x
	}
	var buf [20]byte
	i := len(buf) - 1
	for x > 0 {
		buf[i] = byte(x%10) + '0'
		x /= 10
		i--
	}
	os.Stdout.WriteString(string(buf[i:]))
}

func main() {
	points := &point{}

	setPoint(points)

	os.Stdout.WriteString("x = ")
	printInt(points.x)
	os.Stdout.WriteString(", y = ")
	printInt(points.y)
	os.Stdout.WriteString("\n")
}
