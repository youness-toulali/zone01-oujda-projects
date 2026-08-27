package piscine

func ActiveBits(n int) int {
	Count := 0
	for n > 0 {
		if n&1 == 1 {
			Count++
		}
		n = n >> 1
	}
	return Count
}
