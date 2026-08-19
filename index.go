package piscine

func Index(s string, toFind string) int {
	if len(s) < 1 || len(toFind) > len(s) {
		return -1
	}
	isStrFound := true
	for i := 0; i < len(s); i++ {
		isStrFound = true
		for j := 0; j < len(toFind); j++ {
			if s[i+j] != toFind[j] {
				isStrFound = false
				break
			}
		}
		if isStrFound {
			return i
		}
	}
	return -1
}
