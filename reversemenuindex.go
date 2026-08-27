package piscine

func ReverseMenuIndex(menu []string) []string {
	i := len(menu) - 1
	Count := 0
	for i > Count {
		menu[Count], menu[i] = menu[i], menu[Count]
		Count++
		i--
	}
	return menu
}
