package piscine

func BasicAtoi(s string) int {

	StrToInt := 0
	var Num byte = 0
	for i := 0; i < len(s); i++ {
		if s[i] <= '9' && s[i] >= '0' {
			Num = s[i] - '0'
			StrToInt = (StrToInt * 10) + int(Num)
		}
	}
	if StrToInt < 0 {
		StrToInt *= -1
	}
	return StrToInt
}
