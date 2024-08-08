package piscine

func ReverseMenuIndex(menu []string) []string {
	result := make([]string, len(menu))
	ind := 0
	for i := len(menu) - 1; i >= 0; i-- {
		result[ind] = menu[i]
		ind++
	}
	return result
}
