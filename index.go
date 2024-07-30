package piscine

func Index(s string, toFind string) int {
	ind := -1
	for i := 0; i < len(s)-len(toFind); i++ {
		if s[i:i+len(toFind)] == toFind {
			ind = i
			break
		}
	}
	return ind
}
