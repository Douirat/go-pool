package piscine

func SplitWhiteSpaces(s string) []string {
	var fin_str []string
	sub_str := ""
	for i := 0; i < len(s); i++ {
		switch {
		case ((rune(s[i]) == 9 || rune(s[i]) == 32 || rune(s[i]) == 10) && sub_str != ""):
			fin_str = append(fin_str, sub_str)
			sub_str = ""
		case (i == len(s)-1):
			sub_str += string(s[len(s)-1])
			fin_str = append(fin_str, sub_str)
			sub_str = ""
		default:
			sub_str += string(s[i])
		}
	}
	return fin_str
}
