package piscine

func StrRev(s string) string {
	strBytes := []byte(s)
	result := ""

	for _, v := range strBytes {
		result = string(v) + result
	}
	return result
}
