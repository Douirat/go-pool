package piscine

func Join(strs []string, sep string) string {
	elem_str := ""
	for _, v := range strs {
		elem_str += v + sep
	}
	return elem_str
}
