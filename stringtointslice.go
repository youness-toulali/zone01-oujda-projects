package piscine

func StringToIntSlice(str string) []int {
	slc := []int{}
	for _, c := range str {
		cByte := c
		slc = append(slc, int(cByte))
	}
	return slc
}
