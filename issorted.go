package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	nb := 0
	for i := 1; i < len(a); i++ {
		if (a[i] < 0 && a[i-1] > 0) || (a[i] > 0 && a[i-1] < 0) {
			continue
		}
		nb = f(a[i], a[i-1])
		if nb < 0 {
			return false
		}
	}
	return true
}
