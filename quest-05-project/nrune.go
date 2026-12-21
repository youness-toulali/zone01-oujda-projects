package piscine

func NRune(s string, n int) rune {
	sliceS := []rune(s)
	if n > 0 && len(sliceS) > 0 && len(sliceS) >= n {
		return sliceS[n-1]
	}
	return 0
}
