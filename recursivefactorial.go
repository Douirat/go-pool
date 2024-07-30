package piscine

func RecursiveFactorial(nb int) int {
	// Base case:
	if nb == 0 {
		return 1
	}

	temp := nb

	if temp > 21 || temp < 0 {
		nb = 0
	} else {
		nb *= RecursiveFactorial(nb - 1)
	}
	return nb
}
