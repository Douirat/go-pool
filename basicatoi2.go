package piscine

func BasicAtoi2(str string) int {
	x := 0
	for i := 0; i < len(str); i++ {
		if str[i] >= '0' && str[i] <= '9' {
			x = x*10 + int(str[i]-'0')
		} else {
			x = 0
			break
		}
	}
	return x
}
