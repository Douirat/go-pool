package piscine

func IsUpper(s string) bool {
	myDig := []byte(s)
	for _, v := range myDig {
		if v < 65 || v > 90 {
			return false
		}
	}
	return true
}
