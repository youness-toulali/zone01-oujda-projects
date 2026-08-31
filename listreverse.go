package piscine

func ListReverse(l *List) {
	if l.Head == nil {
		return
	}
	var e []interface{}
	CurrentNode := l.Head
	for CurrentNode != nil {
		e = append(e, CurrentNode.Data)
		CurrentNode = CurrentNode.Next
	}
	eLen := len(e) - 1
	for i := 0; i <= eLen/2; i++ {
		e[i], e[eLen-i] = e[eLen-i], e[i]
	}
	CurrentNode = l.Head
	i := 0
	for CurrentNode != nil {
		CurrentNode.Data = e[i]
		CurrentNode = CurrentNode.Next
		i++
	}
}
