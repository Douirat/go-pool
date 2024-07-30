package piscine

func RecursivePower(nb int, power int) int {
	// Base case:
	if power == 0 {
		return 1
	} else if power < 0 {
		nb = 0
	} else {
		nb *= RecursivePower(nb, (power - 1))
	}
	return nb
}
