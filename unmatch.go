package piscine

func Unmatch(a []int) int {
	IsMatch := true
	for i, n := range a {
		IsMatch = false
		for j := 0; j < len(a); j++ {
			if n == a[j] && i != j {
				IsMatch = true
			}
		}
		if IsMatch == false {
			return n
		}
	}
	return -1
}
