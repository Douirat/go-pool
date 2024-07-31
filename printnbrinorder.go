package piscine

import (
	"github.com/01-edu/z01"
)

// Display my runes:
func DisplaySlide(s []rune) {
	for i := 0; i < len(s); i++ {
		z01.PrintRune(s[i])
	}
}

func sortRunes(arr []rune) {
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr)-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune(48)
	} else {
		var x int
		var y rune
		var arr []rune
		for n > 0 {
			x = n % 10
			y = rune(48 + x)
			arr = append(arr, y)
			n /= 10
		}
		sortRunes(arr)
		DisplaySlide(arr)
	}
}
