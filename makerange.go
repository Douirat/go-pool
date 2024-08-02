package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	ind := 0
	ints_slice := make([]int, (max - min))
	for i := min; i < max; i++ {
		ints_slice[ind] = i
		ind++
	}
	return ints_slice
}
