package piscine

func ListSize(l *List) int {
	count := 0
	if l.Head == nil {
		return count
	} else {
		temp := l.Head
		for temp != nil {
			count++
			temp = temp.Next
		}
	}
	return count
}
