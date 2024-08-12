package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushFront(l *List, data interface{}) {
	new_node := new(NodeL)
	new_node.Data = data
	new_node.Next = nil
	l.Tail = l.Head
	if l.Head == nil {
		l.Head = new_node
		l.Tail = l.Head
	} else {
		new_node.Next = l.Head
		l.Head = new_node
	}
}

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
