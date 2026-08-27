package piscine

func ActiveBits(n int) int {
	i := 1
	Count := 0
	for i <= n {
		i *= 2
		Count++
	}
	return Count
}
