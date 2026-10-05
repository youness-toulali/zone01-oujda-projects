package main

import (
	"os"
	"strconv"
	"strings"
)

func ToLower(s string) string {
	return strings.ToLower(s)
}
func ToUpper(s string) string {
	return strings.ToUpper(s)
}
func Capitalize(s string) string {
	if len(s) < 1 {
		return ""
	}
	strCapitalize := []rune(s)
	for i, v := range strCapitalize {
		if v >= 'a' && v <= 'z' {
			if i > 0 {
				c := s[i-1]
				if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
					strCapitalize[i] = rune(s[i] - 32)
				}
			} else {
				strCapitalize[i] = rune(s[i] - 32)
			}
		} else if v >= 'A' && v <= 'Z' {
			if i > 0 {
				c := s[i-1]
				if !((c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9')) {
					strCapitalize[i] = rune(s[i] + 32)
				}
			}
		} else if v > 127 {
			if i > 0 {
				ch := []rune(strings.ToLower(string(v)))
				strCapitalize[i] = ch[0]
			} else {
				ch := []rune(strings.ToUpper(string(v)))
				strCapitalize[i] = ch[0]
			}
		}
	}
	return string(strCapitalize)
}
func HexToStrDecimal(s string) string {
	Hex, err := strconv.ParseUint(s, 16, 64)
	//Num := ""
	if err == nil {
		return strconv.FormatUint(Hex, 10)
	}
	return s
}
func BinToStrDecimal(s string) string {
	bin, err := strconv.ParseUint(s, 2, 64)
	Num := ""
	if err == nil {
		Num = strconv.FormatUint(bin, 10)
	}
	return Num
}
func JoinWithFilter(strs []string, sep, Filter string) string {
	str := ""
	space := ""
	for i := 0; i < len(strs)-1; i++ {
		if strs[i] == Filter {
			continue
		}
		str += space + strs[i]
		space = " "
	}
	LastWord := strs[len(strs)-1]
	if LastWord != Filter {
		str += space + LastWord
	}
	return str
}
func ModifyPrevWords(f func(s string) string, slcStr, slcAvoid []string, Index, TotalWords int) {
	Count := 0
	//Word := ""
	for i := Index; i >= 0; i-- {
		if Count >= TotalWords {
			break
		}
		if IsStrIn(slcStr[i], slcAvoid) {
			continue
		}
		Count++
		slcStr[i] = f(slcStr[i])
	}
}
func IsStrIn(str string, slcIn []string) bool {
	for _, s := range slcIn {
		if s == str {
			return true
		}
	}
	return false
}
func IsRuneIn(aRune rune, slcIn []rune) bool {
	for _, r := range slcIn {
		if r == aRune {
			return true
		}
	}
	return false
}
func StrPunctuationsFormat(s string, slcPunctuations []rune) string {
	strResult := ""
	strTemp := ""
	for i, r := range s {
		if r == ' ' {
			strTemp += " "
			continue
		}
		if IsRuneIn(r, slcPunctuations) {
			strResult += string(r)
			strTemp = ""
			if i+1 < len(s) {
				if !IsRuneIn(rune(s[i+1]), slcPunctuations) {
					if s[i+1] != ' ' {
						strResult += " "
					}
				}
			}
		} else {
			strResult += strTemp + string(r)
			strTemp = ""
		}
	}
	return strResult
}
func StrQuotationMarkFormat(s string, quotationMark rune) string {
	if len(s) == 0 {
		return ""
	}
	strResult := ""
	strTemp := ""
	isQuoteOpen := false
	slcStr := []rune(s)
	strLen := len(slcStr) - 1
	for i := 0; i <= strLen; i++ {
		if rune(slcStr[i]) != quotationMark {
			if slcStr[i] == ' ' {
				strTemp += " "
			} else {
				strResult += strTemp + string(slcStr[i])
				strTemp = ""
			}
		} else {
			if !isQuoteOpen {
				strResult += strTemp + string(slcStr[i])
				if i > 0 {
					if slcStr[i-1] == ' ' {
						isQuoteOpen = true
					}
				}
				if i < strLen {
					if slcStr[i+1] == ' ' {
						isQuoteOpen = true
					}
					for rune(slcStr[i+1]) == ' ' {
						i++
					}
				}
				strTemp = ""
			} else {
				if slcStr[i-1] == ' ' {
					isQuoteOpen = false
				} else if i < strLen {
					if slcStr[i+1] == ' ' {
						isQuoteOpen = false
					}
				}
				strResult += string(slcStr[i])
				strTemp = ""
			}
		}
	}
	return strResult
}
func DevideStrPunctuations(s string, slcPunctuations []rune) string {
	strResult := ""
	strTemp := ""
	for i, r := range s {
		if r == ' ' {
			strTemp += " "
			continue
		}
		if IsRuneIn(r, slcPunctuations) {
			strResult += " " + string(r)
			strTemp = ""
			if i+1 < len(s) {
				if !IsRuneIn(rune(s[i+1]), slcPunctuations) {
					if s[i+1] != ' ' {
						strResult += " "
					}
				}
			}
		} else {
			strResult += strTemp + string(r)
			strTemp = ""
		}
	}
	return strResult
}
func slcRuneToslcString(slcRune []rune) []string {
	slcStr := []string{}
	for _, r := range slcRune {
		slcStr = append(slcStr, string(r))
	}
	return slcStr
}
func TotalWordsToModify(slcString []string, i int) (Total, IndexOfNum int) {

	Total = -1
	if i >= len(slcString)-2 {
		return Total, -1
	}
	isCommaFound := false
	NextWord := slcString[i+2]
	//Index1, Index2 := 0, 0
	for j := i + 1; j < len(slcString); j++ {
		if slcString[j] == "" {
			continue
		} else if slcString[j] == "," {
			if isCommaFound {
				return -1, -1
			}
			isCommaFound = true
		} else if isCommaFound == false {
			return -1, -1
		} else if isCommaFound {
			NextWord = slcString[j]
			IndexOfNum = j
			break
		}
	}

	NextWordLen := len(NextWord) - 1
	if NextWord[NextWordLen] != ')' {
		return Total, -1
	}
	NextWord = NextWord[:NextWordLen]
	n, err := strconv.Atoi(NextWord)
	if err != nil {
		return Total, -1
	}
	Total = n
	return Total, IndexOfNum

}
func ManipulateVowels(slcStr []string, slcVowels []rune, slc1Options, slc2Options []string, slcAvoid []string, slcAvoidRunes []rune) {
	Num := 0
	IndexOfWord := -1
	IndexOfNum := 0
	PrevStr := ""
	strTemp := ""
	IsAFound := false
	for i, s := range slcStr {
		if i == 0 || s == "" {
			continue
		}
		IsAFound = true
		if slcStr[i-1] != "" {
			PrevStr = slcStr[i-1]
			IndexOfWord = i - 1
		} else {
			continue
		}
		if PrevStr != "a" && PrevStr != "A" {
			if len(PrevStr) <= 1 {
				continue
			}
			slcPrevStr := []rune(PrevStr)
			for _, r := range slcPrevStr {
				if IsRuneIn(r, slcAvoidRunes) {
					strTemp += string(r)
					continue
				}
				if r != 'a' && r != 'A' {
					strTemp = ""
					IsAFound = false
					break
				} else {
					strTemp += string(r) + "n"
				}
				//IndexOfCharA = j
				//break
			}
		} else {
			strTemp = PrevStr
		}
		if !IsAFound {
			continue
		}
		if IsRuneIn(rune(s[0]), slcVowels) {
			slcStr[i-1] = strTemp + "n"
		} else {
			for j := i; j < len(slcStr); j++ {
				strWord := slcStr[j]
				if strWord == "" {
					continue
				}
				if IsStrIn(strWord, slc1Options) {
					continue
				} else if IsStrIn(strWord, slc2Options) {
					Num, IndexOfNum = TotalWordsToModify(slcStr, j)
					if Num > 0 {
						j += 2
					} else if Num == -1 {
						j += 1
						IndexOfNum = j + 1
					}
					continue
				}
				if IsRuneIn(rune(slcStr[IndexOfNum][0]), slcVowels) {
					slcStr[IndexOfWord] = strTemp
				}
				break
			}
		}
	}
}
func StrRuneReplace(str string, runeToRep rune, repWith string) string {
	strResult := ""
	for _, r := range str {
		if r == runeToRep {
			strResult += repWith
		} else {
			strResult += string(r)
		}
	}
	return strResult
}
func RemoveOneSpaceAfterRune(str string, ARune rune) string {
	if str == "" {
		return ""
	}
	slcStr := []rune(str)
	strResult := string(slcStr[0])
	strLen := len(slcStr) - 1
	for i := 1; i <= strLen; i++ {
		if rune(slcStr[i-1]) == ARune {
			if slcStr[i] == ' ' {
				continue
			}
		}
		strResult += string(slcStr[i])
	}
	return strResult
}
func ManipulateFileContent(FileContent string) string {
	slcPunctuations := []rune{',', '.', '!', '?', ':', ';', '\n'}
	DataResult := DevideStrPunctuations(FileContent, slcPunctuations)
	slcPunctuations = []rune{',', '.', '!', '?', ':', ';'}
	slcString := strings.Split(DataResult, " ")
	RepWith := ":##:"
	slc1Options := []string{"(cap)", "(up)", "(low)", "(hex)", "(bin)", RepWith}
	slc2Options := []string{"(cap", "(up", "(low"}
	slcVowels := []rune{'a', 'e', 'i', 'o', 'u'}
	slcStrAvoid := slcRuneToslcString(slcPunctuations)
	slcStrAvoid = append(slcStrAvoid, RepWith, "'", "")
	slcAvoidRunes := []rune{}
	slcAvoidRunes = append(slcAvoidRunes, '\'', '"')
	slcResult := []string(slcString)
	CurrWord := ""
	ModifyWordsNum := 1
	IndexOfNum := 0
	Index := 0
	ManipulateVowels(slcResult, slcVowels, slc1Options, slc2Options, slcStrAvoid, slcAvoidRunes)
	for i, s := range slcString {
		if s == RepWith || s == "" {
			continue
		}
		CurrWord = s
		ModifyWordsNum = 1
		if IsStrIn(CurrWord, slc2Options) {
			ModifyWordsNum, IndexOfNum = TotalWordsToModify(slcString, i)
			if ModifyWordsNum < 1 {
				continue
			}
			slcResult[i+1] = RepWith
			slcResult[IndexOfNum] = RepWith
		} else if !IsStrIn(CurrWord, slc1Options) {
			continue
		}
		slcResult[i] = RepWith
		Index = i - 1
		if i == 0 {
			continue
		}
		switch CurrWord {
		case "(cap)", "(cap":
			ModifyPrevWords(Capitalize, slcResult, slcStrAvoid, Index, ModifyWordsNum)
		case "(up)", "(up":
			ModifyPrevWords(ToUpper, slcResult, slcStrAvoid, Index, ModifyWordsNum)
		case "(low)", "(low":
			ModifyPrevWords(ToLower, slcResult, slcStrAvoid, Index, ModifyWordsNum)
		case "(hex)":
			ModifyPrevWords(HexToStrDecimal, slcResult, slcStrAvoid, Index, ModifyWordsNum)
		case "(bin)":
			ModifyPrevWords(BinToStrDecimal, slcResult, slcStrAvoid, Index, ModifyWordsNum)
		}
	}
	strResult := JoinWithFilter(slcResult, " ", RepWith)
	strResult = StrPunctuationsFormat(strResult, slcPunctuations)
	strResult = StrQuotationMarkFormat(strResult, '\'')
	strResult = RemoveOneSpaceAfterRune(strResult, '\n')
	return strResult
}
func GoReloaded() {
	Args := os.Args[1:]
	if len(Args) != 2 {
		return
	}
	FileContent, ReadFileErr := os.ReadFile(Args[0])
	if ReadFileErr != nil {
		return
	}
	FileName := Args[1]
	AvoidFileNames := []string{"main.go", "go.mod"}
	if IsStrIn(FileName, AvoidFileNames) {
		return
	}
	if len(string(FileContent)) <= 1 {
		os.WriteFile((FileName), FileContent, 0644)
		return
	}
	DataResult := ManipulateFileContent(string(FileContent))
	os.WriteFile(FileName, []byte(DataResult), 0644)
}
func main() {
	GoReloaded()
}
