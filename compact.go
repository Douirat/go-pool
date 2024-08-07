package piscine

func Compact(ptr *[]string) int {
	slice := *ptr
	result := make([]string, 0, len(slice))
	for _, str := range slice {
		if str != "" {
			result = append(result, str)
		}
	}
	*ptr = result
	return len(*ptr)
}
