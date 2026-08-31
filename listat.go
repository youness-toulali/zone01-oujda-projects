package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	if l == nil {
		return nil
	}
	CurrentNode := l
	Counter := 0
	for CurrentNode != nil {
		if Counter == pos {
			return CurrentNode
		}
		CurrentNode = CurrentNode.Next
		Counter++
	}
	return nil
}
