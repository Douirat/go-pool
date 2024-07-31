package piscine

func IsPrintable(s string) bool {
	str_bytes := []byte(s)
		for _, v := range str_bytes {
			if v < 32 || v > 126 {
				return false
			}
		}
		return true
}
