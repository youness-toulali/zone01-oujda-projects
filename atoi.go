package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}
	SToI := 0
	Digit := 0
	var IsNegative bool = false
	if s[0] == '-' {
		IsNegative = true
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= 48 && s[i] <= 57 {
			Digit = int(s[i] - 48)
			SToI = (SToI * 10) + Digit
		} else if IsNegative == false || i > 0 {
			if i != 0 || s[0] != '+' {
				return 0
			}
		}
	}
	if IsNegative == true {
		SToI *= -1
	}
	return SToI
}
