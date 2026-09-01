package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListRemoveIf(l *List, data_ref interface{}) {
	if l.Head == nil {
		return
	}
	PrevNode := l.Head
	for PrevNode.Data == data_ref {
		PrevNode = PrevNode.Next
		if PrevNode == nil {
			break
		}
	}
	l.Head = PrevNode
	if PrevNode == nil {
		l.Tail = nil
		return
	}
	CurrentNode := l.Head.Next

	for CurrentNode != nil {
		if CurrentNode.Data == data_ref {
			PrevNode.Next = CurrentNode.Next
		} else {
			PrevNode = CurrentNode
		}
		CurrentNode = CurrentNode.Next
	}
	l.Tail = PrevNode
}
