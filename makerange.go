package piscine

func MakeRange(min, max int) []int {
	var slcInt []int
	if min >= max {
		return slcInt
	}
	Size := max - min
	slcInt = make([]int, Size)
	for i := 0; i < Size; i++ {
		slcInt[i] = min + i
	}
	return slcInt
}
