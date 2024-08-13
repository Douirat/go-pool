package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	count := -1
	temp := l
	for temp != nil {
		count++
		if count == pos {
			return temp
		}
		temp = temp.Next
	}
	return nil
}
