package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {

	if l.Head == nil {
		l.Head = &NodeL{data, nil}
		l.Tail = l.Head
	} else {
		temp := l.Head
		for temp.Next != nil {
			temp = temp.Next
		}
		temp.Next = &NodeL{data, nil}
		l.Tail = &NodeL{data, nil}
	}
}
