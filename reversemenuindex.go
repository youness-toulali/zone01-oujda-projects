package piscine

func ReverseMenuIndex(menu []string) []string {
	i := len(menu) - 1
	Count := 0
	slc := menu
	for i > Count {
		slc[Count], slc[i] = slc[i], slc[Count]
		Count++
		i--
	}
	return slc
}
