package piscine

func ToLower(s string) string {
	str_bytes := []byte(s)
	for key, value := range str_bytes {
		if value >= 65 && value <= 90 {
			str_bytes[key] = value + 32
		}
	}
	return string(str_bytes)
}
