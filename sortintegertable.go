package piscine

func swap(xp, yp *int) {
	*xp = *xp + *yp
	*yp = *xp - *yp
	*xp = *xp - *yp
}

func SortIntegerTable(table []int) {
	var min int
	for i := 0; i < len(table)-1; i++ {
		min = i
		for j := i + 1; j < len(table); j++ {
			if table[min] >= table[j] {
				min = j
			}
		}
		if min != i {
			swap(&table[min], &table[i])
		}
	}
}
