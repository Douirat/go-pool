package piscine

func Max(arr []int) int {
	if len(arr) == 0 {
		return 0
	}
	max := arr[0]
	for _, v := range arr {
		if v > max {
			max = v
		}
	}
	return max
}

func Unmatch(a []int) int {
	if len(a) == 0 {
		return -1
	}

	max := Max(a)
	count_arr := make([]int, max+1)

	for _, value := range a {
		count_arr[value]++
	}

	for i, v := range count_arr {
		if v%2 == 1 {
			return i
		}
	}

	return -1
}
