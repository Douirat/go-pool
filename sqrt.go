package piscine

func Sqrt(nb int) int {
	sqr := 0
	for i := 1; i <= nb; i++ {
		if (i * i) == nb {
			sqr = i
		}
	}
	return sqr
}
