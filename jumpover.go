package piscine

func JumpOver(str string) string {
	sub_str := ""
	if len(str) < 3 {
		return "\n"
	}
	for i := 2; i < len(str); i += 3 {
		sub_str += string(str[i])
	}
	return sub_str + "\n"
}
