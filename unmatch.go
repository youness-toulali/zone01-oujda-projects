package piscine

func Unmatch(a []int) int {
	IsMatch := true
	Counter := 0
	for i, n := range a {
		Counter = 0
		IsMatch = false
		for j := 0; j < len(a); j++ {
			if n == a[j] && i != j {
				Counter++
				IsMatch = true
			}
		}
		if IsMatch == false || Counter > 1 {
			return n
		}
	}
	return -1
}
