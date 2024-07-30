package piscine

func Index(s string, toFind string) int {
	toSearchFor := []rune(s)
	character := []rune(toFind)[0]
	ind := -1
	for i := 0; i < len(toSearchFor); i++ {
		if toSearchFor[i] == character {
			ind = (i + 1)
			break
		}
	}
	return ind
}
