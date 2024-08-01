package piscine

func Join(strs []string, sep string) string {
	elem_str := ""
	for i, v := range strs {
		if i != len(strs)-1 {
			elem_str += (v + sep)
		} else {
			elem_str += v
		}
	}
	return elem_str
}
