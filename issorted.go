package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	r := true
	l := true
	for i := 1; i < len(a); i++ {
		if f(a[i], a[i-1]) > 0 {
			r = false
		} else if f(a[i], a[i-1]) < 0 {
			l = false
		}
	}
	return r || l
}
