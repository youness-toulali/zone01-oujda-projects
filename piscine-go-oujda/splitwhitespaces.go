package piscine

func SplitWhiteSpaces(s string) []string {
	var slcString []string
	strWord := ""
	for _, v := range s {
		if v != ' ' && v != '\t' && v != '\n' {
			strWord += string(v)
		} else if strWord != "" {
			slcString = append(slcString, strWord)
			strWord = ""
		}
	}
	if len(strWord) > 0 {
		slcString = append(slcString, strWord)
	}
	return slcString
}
