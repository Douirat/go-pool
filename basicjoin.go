package piscine

func BasicJoin(elems []string) string {
	elem_str := ""
	for _, v := range elems {
		elem_str += v
	}
	return elem_str
}
