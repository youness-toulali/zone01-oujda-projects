package piscine

func ToLower(s string) string {
	if len(s) < 1 {
		return ""
	}
	strToLower := []rune(s)
	for i, v := range s {
		if v >= 'A' && v <= 'Z' {
			strToLower[i] = rune(s[i] + 32)
		}
	}
	return string(strToLower)
}
