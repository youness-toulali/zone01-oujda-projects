package piscine

func FirstRune(s string) rune {
	sliceS := []rune(s)
	if len(sliceS) < 1 {
		return 0
	}
	return sliceS[0]
}
