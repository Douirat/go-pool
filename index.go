package piscine

func Index(s string, toFind string) int {
	toSearchFor := []rune(s)
	character := []rune(toFind)[0]
	ind := -1
	for i := 0; i < len(toSearchFor); i++ {
		if toSearchFor[i] == character {
			if ind == -1 {
				ind = 1
			} else {
				ind++
			}
		}
	}
	return ind
}
