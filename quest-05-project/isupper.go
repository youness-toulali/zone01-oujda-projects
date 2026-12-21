package piscine

func IsUpper(s string) bool {
	if len(s) < 1 {
		return false
	}
	for _, v := range s {
		if v < 'A' || v > 'Z' {
			return false
		}
	}
	return true
}
