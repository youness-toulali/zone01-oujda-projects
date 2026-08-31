package piscine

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
