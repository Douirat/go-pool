package piscine

func ToUpper(s string) string {
	str_bytes := []byte(s)
	for key, value := range str_bytes {
		if value >= 97 && value <= 122 {
			str_bytes[key] = value - 32
		}
	}
	return string(str_bytes)
}
