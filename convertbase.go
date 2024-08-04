package piscine

func atoi(val int) []rune {
	x := 0
	var y int
	var r []rune
	for val > 0 {
		y = val % 10
		x = (y + 48)
		r = append(r, rune(x))
		val /= 10
	}
	return r
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	arr := make([]int, len(baseTo))
	result := ""
	xpo := 1
	decimal_val := 0
	binary_base := len(baseFrom)
	for i := range arr {
		arr[i] = xpo
		xpo *= binary_base
	}
	ind := 0
	for i := len(nbr) - 1; i >= 0; i-- {
		if rune(nbr[i]) == 49 {
			decimal_val += arr[ind]
		}
		ind++
	}
	intRune := atoi(decimal_val)

	for x := len(intRune) - 1; x >= 0; x-- {
		result += string(intRune[x])
	}
	return result
}
