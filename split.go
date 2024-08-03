package piscine

func Split(s, sep string) []string {
	sub_string := ""
	var sub_arr []string
	flag := 0
	for i := 0; i < len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			sub_string += s[flag:i]
			sub_arr = append(sub_arr, sub_string)
			sub_string = ""
			flag = i + len(sep)
		}
	}

	for j := len(s) - len(sep) - 1; j >= 0; j-- {
		if s[j:j+len(sep)] == sep {
			sub_string += s[j+len(sep):]
			sub_arr = append(sub_arr, sub_string)
			break
		}
	}
	return sub_arr
}
