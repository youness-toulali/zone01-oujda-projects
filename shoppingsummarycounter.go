package piscine

func StrWords(s string) []string {
	slcStr := []string{}
	word := ""
	for _, c := range s {
		if c != ' ' {
			word += string(c)
		} else {
			slcStr = append(slcStr, word)
			word = ""
		}
	}
	if word != "" {
		slcStr = append(slcStr, word)
	}
	return slcStr
}

func CountWordInStr(s string, word string) int {
	slcStr := StrWords(s)
	Counter := 0
	for _, w := range slcStr {
		if w == word {
			Counter++
		}
	}
	return Counter
}

func ShoppingSummaryCounter(str string) map[string]int {
	aMap := make(map[string]int)
	if len(str) < 1 {
		aMap[""] = 1
		return aMap
	} else if str == " " {
		aMap[""] = 2
		return aMap
	}
	word := ""
	for _, c := range str {
		if c != ' ' {
			word += string(c)
		} else {
			if aMap[word] == 0 {
				aMap[word] = CountWordInStr(str, word)
			}
			word = ""
		}
	}
	if word != "" {
		if aMap[word] == 0 {
			aMap[word] = CountWordInStr(str, word)
		}
	}
	if len(aMap) == 1 {
		aMap[""] = 1
	}
	return aMap
}
