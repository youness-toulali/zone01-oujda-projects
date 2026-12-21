package piscine

func IsLower(s string) bool {
	if len(s) < 1 {
		return false
	}
	for _, v := range s {
		if v < 'a' || v > 'z' {
			return false
		}
	}
	return true
}
