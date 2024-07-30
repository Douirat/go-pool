package piscine

func IsLower(s string) bool {
	myDig := []byte(s)
	for _, v := range myDig {
		if v < 97 || v > 122 {
			return false
		}
	}
	return true
}
