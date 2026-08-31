package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListSize(l *List) int {
	if l.Head == nil {
		return 0
	}
	Count := 1
	CurrentNode := l.Head
	for CurrentNode.Next != nil {
		Count++
		CurrentNode = CurrentNode.Next
	}
	return Count
}