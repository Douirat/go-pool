package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}
	var ints_slice []int
	for i := min; i < max; i++ {
		ints_slice = append(ints_slice, i)
	}
	return ints_slice
}
