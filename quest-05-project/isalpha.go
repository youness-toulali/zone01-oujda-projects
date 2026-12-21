package piscine

func IsAlpha(s string) bool {
	if len(s) < 1 {
		return true
	}
	for _, v := range s {
		if (v < 'a' || v > 'z') && (v < 'A' || v > 'Z') && (v < '0' || v > '9') {
			return false
		}
	}
	return true
}
