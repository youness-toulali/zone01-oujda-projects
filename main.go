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
	isCapitalized := false
	for i, v := range strCapitalize {
		if ((v >= 'a' && v <= 'z') || v > 127) && isCapitalized == false {
			ch := []rune(strings.ToUpper(string(v)))
			if ch[0] == (v) {
				continue
			}
			strCapitalize[i] = ch[0]
			isCapitalized = true
		} else if v >= 'A' && v <= 'Z' && i > 0 && isCapitalized {
			ch := []rune(strings.ToLower(string(v)))
			strCapitalize[i] = ch[0]
		}
	}
	return string(strCapitalize)
}
func HexToStrDecimal(s string) string {
	if s[0] == '-' {
		Hex, err := strconv.ParseInt(s, 16, 64)
		if err == nil {
			return strconv.FormatInt(Hex, 10)
		}
	} else {
		Hex, err := strconv.ParseUint(s, 16, 64)
		if err == nil {
			return strconv.FormatUint(Hex, 10)
		}
	}
	return s
}
func BinToStrDecimal(s string) string {
	if s[0] == '-' {
		bin, err := strconv.ParseInt(s, 2, 64)
		if err == nil {
			return strconv.FormatInt(bin, 10)
		}
	} else {
		bin, err := strconv.ParseUint(s, 2, 64)
		if err == nil {
			return strconv.FormatUint(bin, 10)
		}
	}
	return s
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
func ModifyPrevWords(f func(s string) string, slcStr, slcAvoid []string, slcAvoidRunes []rune, Index, TotalWords int) {
	Count := 0
	for i := Index; i >= 0; i-- {
		if Count >= TotalWords {
			break
		}
		if IsStrIn(slcStr[i], slcAvoid) {
			continue
		} else if IsStringContainsOnly(slcStr[i], slcAvoidRunes) {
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
func FindFirstRune(str string, slcAvoid []rune) (foundRune rune, index int) {
	for i, r := range str {
		if IsRuneIn(r, slcAvoid) {
			continue
		}
		return r, i
	}
	return '!', -1
}
func IsStringContainsOnly(str string, slcRunes []rune) bool {
	for _, r := range str {
		if IsRuneIn(r, slcRunes) {
			continue
		}
		return false
	}
	return true
}
func ManipulateVowels(slcStr []string, slcVowels []rune, slc1Options, slc2Options, slcAvoid []string, slcAvoidRunes []rune) {
	slcStrLen := len(slcStr) - 1
	PrevWord := ""
	PrevWordChecked := false
	CurrWord := ""
	IndexOfNum := -1
	IndexOfCharA := -1
	IndexOfPrevWord := -1
	for i, s := range slcStr {
		if i <= IndexOfNum || s == "" || s == "\n" {
			continue
		}
		CurrWord = s
		if IsStrIn(CurrWord, slc1Options) || IsStrIn(CurrWord, slcAvoid) {
			continue
		} else if IsStrIn(CurrWord, slcAvoid) {
			continue
		} else if IsStrIn(CurrWord, slc2Options) {
			_, IndexOfNum = TotalWordsToModify(slcStr, i)
			if IndexOfNum > 0 {
				continue
			}
		}
		if PrevWord == "" {
			PrevWord = s
			IndexOfPrevWord = i
			continue
		}
		if PrevWordChecked == false {
			if len(PrevWord) == 1 {
				if PrevWord != "a" && PrevWord != "A" {
					PrevWord = s
					IndexOfPrevWord = i
					continue
				} else if IndexOfPrevWord >= slcStrLen {
					continue
				}
				IndexOfCharA = 0
			} else {
				Ch, index := FindFirstRune(PrevWord, slcAvoidRunes)
				if index < 0 || (Ch != 'a' && Ch != 'A') {
					PrevWord = s
					IndexOfPrevWord = i
					continue
				} else if !IsStringContainsOnly(PrevWord[index+1:], slcAvoidRunes) {
					PrevWord = s
					IndexOfPrevWord = i
					continue
				}
				IndexOfCharA = index
			}
			PrevWordChecked = true
		}
		ch, index := FindFirstRune(CurrWord, slcAvoidRunes)
		if index < 0 {
			continue
		}
		ch = rune(ToLower(string(ch))[0])
		if !IsRuneIn(ch, slcVowels) {
			PrevWord = CurrWord
			IndexOfPrevWord = i
			PrevWordChecked = false
			continue
		}
		newStr := PrevWord[:IndexOfCharA+1]
		newStr += "n" + PrevWord[IndexOfCharA+1:]
		slcStr[IndexOfPrevWord] = newStr
		PrevWord = CurrWord
		IndexOfPrevWord = i
		PrevWordChecked = false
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
func ReplaceInSlice(slcStr []string, RepWith string, from, to int) {
	for i := from; i <= to; i++ {
		slcStr[i] = RepWith
	}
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
	slcStrAvoid := []string{}
	slcStrAvoid = append(slcStrAvoid, RepWith, "\n")
	slcAvoidRunes := []rune(slcPunctuations)
	slcAvoidRunes = append(slcAvoidRunes, '\'', '"')
	slcResult := []string(slcString)
	CurrWord := ""
	ModifyWordsNum := 1
	IndexOfNum := 0
	Index := 0
	ManipulateVowels(slcResult, slcVowels, slc1Options, slc2Options, slcStrAvoid, slcAvoidRunes)
	for i, s := range slcString {
		if s == RepWith || s == "" || s == "\n" {
			continue
		}
		CurrWord = s
		ModifyWordsNum = 1
		if IsStrIn(CurrWord, slc2Options) {
			ModifyWordsNum, IndexOfNum = TotalWordsToModify(slcString, i)
			if IndexOfNum < 1 {
				continue
			}
			ReplaceInSlice(slcResult, RepWith, i+1, IndexOfNum)
			if ModifyWordsNum < 1 {
				slcResult[i] = RepWith
				continue
			}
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
			ModifyPrevWords(Capitalize, slcResult, slcStrAvoid, slcAvoidRunes, Index, ModifyWordsNum)
		case "(up)", "(up":
			ModifyPrevWords(ToUpper, slcResult, slcStrAvoid, slcAvoidRunes, Index, ModifyWordsNum)
		case "(low)", "(low":
			ModifyPrevWords(ToLower, slcResult, slcStrAvoid, slcAvoidRunes, Index, ModifyWordsNum)
		case "(hex)":
			ModifyPrevWords(HexToStrDecimal, slcResult, slcStrAvoid, slcAvoidRunes, Index, ModifyWordsNum)
		case "(bin)":
			ModifyPrevWords(BinToStrDecimal, slcResult, slcStrAvoid, slcAvoidRunes, Index, ModifyWordsNum)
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
