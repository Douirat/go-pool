package piscine

func JumpOver(str string) string {
	sub_str := "\n"
	if len(str) < 3 {
		return sub_str
	}
	for i := 2; i < len(str); i += 3 {
		sub_str = string(str[i]) + sub_str
	}
	return sub_str
}
