package piscine

func Compact(ptr *[]string) int {
	der := *ptr
	count := 0
	for i := 0; i < len(der); i++ {
		if (der)[i] == "" || (der)[i] == " " {
			count++
			der = append(der[:i], der[i+1:]...)
		}
	}
	*ptr = der
	return count
}
