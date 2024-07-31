package piscine

func IsNumeric(s string) bool {
	myDig := []byte(s)
	for _, v := range myDig {
		if v < 48 || v > 57 {
			return false
		}
	}
	return true
}
