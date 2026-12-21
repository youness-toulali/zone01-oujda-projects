package piscine

func StringToIntSlice(str string) []int {
	if len(str) < 1 {
		return nil
	}
	slc := []int{}
	for _, c := range str {
		cByte := c
		slc = append(slc, int(cByte))
	}
	return slc
}
