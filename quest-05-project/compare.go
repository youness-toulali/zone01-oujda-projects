package piscine

func Compare(a, b string) int {
	if len(a) < 1 || len(b) < 1 {
		return -1
	}
	if a == b {
		return 0
	}
	MinLen := len(a)
	if len(a) > len(b) {
		MinLen = len(b)
	}
	for i := 0; i < MinLen; i++ {
		if a[i] != b[i] {
			return i - 1
		}
	}
	return MinLen - 1
}
