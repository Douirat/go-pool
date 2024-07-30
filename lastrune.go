package piscine

func LastRune(s string) rune {
	myBytes := []byte(s)
	return rune(myBytes[len(myBytes)-1])
}
