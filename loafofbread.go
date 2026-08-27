package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	} else if len(str) < 5 {
		return "Invalid Output\n"
	}
	strS := ""
	Counter := 0
	for i, r := range str {
		Counter++
		if Counter == 6 {
			if i < len(str)-1 {
				strS += " "
			}
			Counter = 0
		} else {
			if r == ' ' {
				Counter--
				continue
			}
			strS += string(r)
		}
	}
	return strS + "\n"
}
