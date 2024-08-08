package piscine

func Unmatch(a []int) int {
	if len(a) == 0 {
		return -1
	}

	max := Max(a)
	if max < 0 { // Prevent negative indices
		return -1
	}

	count_arr := make([]int, max+1)

	for _, value := range a {
		if value < 0 || value >= len(count_arr) { // Check bounds
			return -1
		}
		count_arr[value]++
	}

	for i, v := range count_arr {
		if v%2 == 1 {
			return i
		}
	}

	return -1
}
