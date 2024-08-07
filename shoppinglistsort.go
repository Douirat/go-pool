package piscine

func ShoppingListSort(slice []string) []string {
	for i := 1; i < len(slice); i++ {
		if len(slice[i]) <= len(slice[i-1]) {
			slice[i], slice[i-1] = slice[i-1], slice[i]
			i = 0
		}
	}

	return slice
}
