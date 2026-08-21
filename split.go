package piscine

func Split(s, sep string) []string {
	var slcSplit []string
	if len(s) < 1 || len(s) < len(sep) {
		return slcSplit
	}

	strWord := ""
	SepFound := false
	sIndex := 0

	for sIndex < len(s)-len(sep) {
		SepFound = true
		for j := 0; j < len(sep); j++ {
			if s[sIndex+j] != sep[j] {
				SepFound = false
				break
			}
		}
		if SepFound == false {
			strWord += string(s[sIndex])
			sIndex++
		} else if SepFound {
			sIndex += len(sep)
			if strWord != "" {
				slcSplit = append(slcSplit, strWord)
				strWord = ""
			}
		}
	}
	strWord += s[len(s)-len(sep):]
    
	slcSplit = append(slcSplit, strWord)
	return slcSplit
}
