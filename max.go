package piscine

func Max(a []int) int {
	if len(a) < 1 {
		return 0
	}
	MaxNum := 0
	for _, v := range a {
		if v > MaxNum {
			MaxNum = v
		}
	}
	return MaxNum
}
