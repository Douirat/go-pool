package piscine

import "github.com/01-edu/z01"

// A base must contain at least 2 characters.
func isValidLen(s string) bool {
	return len(s) >= 2
}

// Each character of a base must be unique.
func isUnique(s string) bool {
	for i := len(s) - 1; i >= 0; i-- {
		for j := 0; j < len(s)-1; j++ {
			if i != j && s[i] == s[j] {
				return false
			}
		}
	}
	return true
}

// A base should not contain + or - ch	x := nbraracters.
func isValidContent(s string) bool {
	rune_str := []rune(s)
	for i := 1; i < len(s); i++ {
		if rune_str[i] == '-' || rune_str[i] == '+' {
			return false
		}
	}
	return true
}

func PrintNbrBase(nbr int, base string) {
	isNeg := false
	if isValidLen(base) && isUnique(base) && isValidContent(base) {
		if nbr < 0 {
			nbr *= -1
			isNeg = true
		}
		var x int
		var xpos []int
		for nbr > 0 {
			x = nbr % len(base)
			xpos = append(xpos, x)
			nbr /= len(base)
		}
		indeces := make([]int, len(xpos))
		ind := 0

		for i := len(xpos) - 1; i >= 0; i-- {
			indeces[ind] = xpos[i]
			ind++
		}
		runes_base := []rune(base)
		for i := 0; i < len(indeces); i++ {
			if isNeg == true {
				z01.PrintRune('-')
				isNeg = false
			}
			z01.PrintRune(runes_base[indeces[i]])
		}
		z01.PrintRune('\n')
	} else {
		z01.PrintRune('N')
		z01.PrintRune('V')
		z01.PrintRune('\n')
	}
}
