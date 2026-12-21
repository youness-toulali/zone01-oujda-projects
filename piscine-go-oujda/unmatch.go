package piscine

func Unmatch(a []int) int {
	Counter := 0
	for i, n := range a {
		Counter = 0
		for j := 0; j < len(a); j++ {
			if n == a[j] && i != j {
				Counter++
			}
		}
		if Counter%2 == 0 {
			return n
		}
	}
	return -1
}
