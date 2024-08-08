package piscine

func Max(arr []int) int {
	var max int
	for i := 0; i < len(arr); i++ {
		max = arr[i]
		for j := 0; j < len(arr); j++ {
			if i != j && arr[j] > max {
				max = arr[j]
			}
		}
	}
	return max
}

func Unmatch(a []int) int {
	matched := -1
	max := Max(a)
	count_arr := make([]int, max+1)
	for i := 0; i < len(a); i++ {
		count_arr[a[i]]++
	}

	for j := 0; j < len(count_arr); j++ {
		if count_arr[j] != 0 && count_arr[j]%2 == 1 {
			matched = count_arr[j]
			break
		}
	}
	return matched
}
