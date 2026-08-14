package piscine

func BasicAtoi2(s string) int {
	SToInt := 0
	Digit := 0
	for i := 0; i < len(s); i++ {
		if s[i] <= '9' && s[i] >= '0' {
			Digit = int(s[i] - 48)
			SToInt = (SToInt * 10) + Digit
		} else {
			return 0
		}
	}
	return SToInt
}
