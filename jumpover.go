package piscine

func JumpOver(str string) string {
	if len(str) <= 2 {
		return "\n"
	}
	str1 := ""
	Counter := 0
	for _, c := range str {
		Counter++
		if Counter == 3 {
			str1 += string(c)
			Counter = 0
		}
	}
	str1 += "\n"
	return str1
}
