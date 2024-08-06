package piscine

// Declare a function that prints a number:
func PrintNbr(i int) {
	print(i)
}

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
	print("\n")
}
