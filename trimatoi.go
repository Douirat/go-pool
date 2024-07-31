package piscine

func TrimAtoi(s string) int {
	str := []rune(s)
	x := 0
	y := 1
	for i := 0; i < len(str); i++ {
		if str[i] >= 48 && str[i] <= 57 {
			x = (x * 10) + (int(str[i]) - 48)
		} else if x == 0 && str[i] == 45 {
			y = -1
		}
	}
	return x * y
}
