package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	for i := 1; i < len(a); i++ {
		if f(a[i], a[i-1]) <= 0 {
			return false
		}
	}
	return true
}
