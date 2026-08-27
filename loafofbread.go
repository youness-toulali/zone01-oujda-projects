package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	} else if len(str) < 5 {
		return "Invalid Output\n"
	}
	strS := ""
	Counter := 0
	for _, r := range str {
		Counter++
		if Counter == 6 {
			strS += " "
			Counter = 0
		} else {
			if r == ' ' {
				Counter--
				continue
			}
			strS += string(r)
		}
	}
	if len(strS) == 0 {
		return "Invalid Output\n"
	}
	str2 := ""
	word := ""
	if strS[len(strS)-1] == ' ' {
		for _, r := range strS {
			if r != ' ' {
				word += string(r)
			} else {
				if word != "" {
					if len(str2) > 0 {
						str2 += " "
					}
					str2 = str2 + word
				}
				word = ""
			}
		}
	} else {
		return strS + "\n"
	}
	return str2 + "\n"
}
