package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	nb := 0
	for i := 1; i < len(a); i++ {
		nb = f(a[i], a[i-1])
		if nb <= a[i-1] {
			return false
		}
	}
	return true
}
