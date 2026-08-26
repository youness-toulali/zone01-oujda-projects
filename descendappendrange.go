package piscine

func DescendAppendRange(max, min int) []int {
	if max <= min {
		return []int{}
	}
	slc := []int{}
	for i := max; i > min; i-- {
		slc = append(slc, i)
	}
	return slc
}
