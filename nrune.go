package piscine

func NRune(s string, n int) rune {
	sentence := []rune(s)
	if n > 0 && n <= len(s) {
		return sentence[n-1]
	}
	return 0
}
