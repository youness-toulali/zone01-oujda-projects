package piscine

func Map(f func(int) bool, a []int) []bool {
	slcBool := []bool{}
	for _, n := range a {
		if f(n) {
			slcBool = append(slcBool, true)
		} else {
			slcBool = append(slcBool, false)
		}
	}
	return slcBool
}
