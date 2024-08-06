package piscine

func Map(f func(int) bool, a []int) []bool {
	size := len(a)
	booleans := make([]bool, size)
	for i := 0; i < len(a); i++ {
		booleans[i] = f(a[i])
	}
	return booleans
}
