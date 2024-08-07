package piscine

func Compact(ptr *[]string) int {
	slice := *ptr
	result := make([]string, 0, len(slice))
	count := 0
	for _, str := range slice {
		if str != "" && str != " " {
			result = append(result, str)
		} else {
			count++
		}
	}
	*ptr = result
	return count
}
