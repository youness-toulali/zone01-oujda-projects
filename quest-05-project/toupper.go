package piscine

func ToUpper(s string) string {
	if len(s) < 1 {
		return ""
	}
	strToUpper := []rune(s)
	for i, v := range s {
		if v >= 'a' && v <= 'z' {
			strToUpper[i] = rune(s[i] - 32)
		}
	}
	return string(strToUpper)
}
