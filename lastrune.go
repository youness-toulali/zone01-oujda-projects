package piscine

func LastRune(s string) rune {
	sliceS := []rune(s)
	if len(sliceS) < 1 {
		return 0
	}
	return sliceS[len(sliceS)-1]
}
