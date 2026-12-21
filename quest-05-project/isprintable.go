package piscine

func IsPrintable(s string) bool {
	if len(s) < 1 {
		return false
	}

	for _, v := range s {
		if v < 32 || v > 126 {
			return false
		}
	}
	return true
}
