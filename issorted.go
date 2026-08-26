package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	nb := 0
	for i := 0; i < len(a)-1; i++ {
		nb = f(a[i], a[i+1])
		if nb > 0 {
			return false
		}
	}
	return true
}
