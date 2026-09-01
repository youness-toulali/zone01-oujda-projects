package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	if l.Head == nil {
		return nil
	}
	CurrentNode := l.Head
	for CurrentNode != nil {
		if comp(CurrentNode.Data, ref) {
			return &CurrentNode.Data
		}
		CurrentNode = CurrentNode.Next
	}
	return nil
}
