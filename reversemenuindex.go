package piscine

func ReverseMenuIndex(menu []string) []string {
	i := len(menu) - 1
	Count := 0
	slc := make([]string, len(menu))
	for i >= Count {
		slc[Count], slc[i] = menu[i], menu[Count]
		Count++
		i--
	}
	return slc
}
