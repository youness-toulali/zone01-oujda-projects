package piscine

func AppendRange(min, max int) []int {
	var slcInt []int
	for i := min; i < max; i++ {
		slcInt = append(slcInt, i)
	}
	return slcInt
}
