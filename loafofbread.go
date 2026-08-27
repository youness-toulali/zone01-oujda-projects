package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	} else if len(str) < 5 {
		return "Invalid Output\n"
	}
	strS := ""
	Counter := 0
	index := 0
	for _, r := range str {
		Counter++
		if Counter == 6 {
			strS += " "
			index = len(strS)
			Counter = 0
		} else {
			if r == ' ' {
				Counter--
				continue
			}
			strS += string(r)
		}
	}
	IsSpace := true
	for i := index; i < len(strS); i++ {
		if strS[i] != ' ' {
			IsSpace = false
		}
	}
	str2 := ""
	if IsSpace {
		for i := 0; i < index; i++ {
			str2 += string(strS[i])
		}

	}
	return strS + "\n"
}
