package piscine

func AlphaCount(s string) int {
	if len(s) < 1 {
		return 0
	}
	Counter := 0
	for i := 0; i < len(s); i++ {
		if (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= 'A' && s[i] <= 'Z') {
			Counter++
		}
	}
	return Counter
}
