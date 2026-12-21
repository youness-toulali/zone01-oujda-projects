package piscine

func StrRev(s string) string {
	sliceStrRev := []rune(s)
	i := 0
	j := len(sliceStrRev) - 1
	for i < j {
		sliceStrRev[i], sliceStrRev[j] = sliceStrRev[j], sliceStrRev[i]
		i++
		j--
	}
	return string(sliceStrRev)
}
