package piscine

func Max(a []int) int {
	max := 0
	if len(a) < 1 {
		return max
	}
	for _, v := range a {
		if v > max {
			max = v
		}
	}
	return max
}
