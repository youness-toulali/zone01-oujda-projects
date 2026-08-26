package piscine

func Abort(a, b, c, d, e int) int {
	slcNb := [5]int{a, b, c, d, e}
	var CountSmall, CountGreater byte
	for i := byte(0); i < 5; i++ {
		CountGreater, CountSmall = 0, 0
		for j := byte(0); j < 5; j++ {
			if i == j {
				continue
			}
			if slcNb[i] > slcNb[j] {
				CountGreater++
			} else if slcNb[i] < slcNb[j] {
				CountSmall++
			}
		}
		if CountGreater == 2 && CountSmall == 2 {
			return slcNb[i]
		}
	}
	return -1
}
