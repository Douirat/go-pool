package piscine

func AlphaCount(s string) int {
	d := []byte(s)
	count := 0
	for i := 0; i < len(d); i++ {
		if d[i] >= 65 && d[i] <= 90 || d[i] >= 97 && d[i] <= 122 {
			count++
		}

	}
	return count
}
