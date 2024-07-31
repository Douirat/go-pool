package piscine

func IsAlpha(s string) bool {
	if len(s) == 0 {
		return true
	}

	digs := []byte(s)

	for _, v := range digs{
		if (v < 65 || v > 122) && (v < 48 || v > 57) {
			return false
		}
	}
	return true
}