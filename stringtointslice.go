package piscine

func StringToIntSlice(str string) []int {
	size := len(str)
	str_arr := make([]int, size)
	for i := 0; i < len(str); i++ {
		str_arr[i] = int(str[i])
	}
	return str_arr
}
