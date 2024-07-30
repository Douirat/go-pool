package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	controller(n)
}

func controller(n int) {
	if n < 1 || n > 9 {
		return
	}
	temp := make([]int, n)
	firstRound := true
	for temp[0] <= 10-n {
		if checker(temp) {
			if !firstRound {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			printer(temp)
			firstRound = false
		}
		temp[n-1]++
		for i := n - 1; i > 0; i-- {
			if temp[i] > 9 {
				temp[i] = 0
				temp[i-1]++
			}
		}
	}
	z01.PrintRune('\n')
}

func checker(temp []int) bool {
	for i := 0; i < len(temp)-1; i++ {
		if temp[i] >= temp[i+1] {
			return false
		}
	}
	return true
}

func printer(temp []int) {
	for _, number := range temp {
		z01.PrintRune(rune(number + 48)) // convert int to rune
	}
}
