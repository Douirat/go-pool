package piscine

func IterativeFactorial(nb int) int {
	temp := nb
	if temp > 21 || temp < 0 {
		nb = 0
	} else if temp == 0 {
		nb = 1
	} else {
		for i := nb - 1; i > 0; i-- {
			nb *= i
		}
	}
	return nb
}
