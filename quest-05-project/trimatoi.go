package piscine

func TrimAtoi(s string) int {
	if len(s) < 1 {
		return 0
	}
	Num := 0
	Negative := 1
	isFirstDigit := false
	for _, v := range s {
		if v >= '0' && v <= '9' {
			Num = (Num * 10) + int(v-48)
			isFirstDigit = true
		} else if v == '-' && isFirstDigit == false {
			Negative = -1
		}
	}
	return Num * Negative
}
