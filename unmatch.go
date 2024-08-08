package piscine

func Max(arr []int) int {
	var max int
	for i, v := range arr {
		max = v
		for j := 0; j < len(arr); j++ {
			if i != j && arr[j] > max {
				max = arr[j]
			}
		}
	}
	return max + 1
}

func Unmatch(a []int) int {
	matched := -1
	max := Max(a)
	count_arr := make([]int, max)
	for i := 0; i < len(a); i++ {
		count_arr[a[i]]++
	}
	for i, v := range count_arr {
		if v != 0 && v%2 == 1 {
			matched = i
			break
		}
	}
	return matched
}
