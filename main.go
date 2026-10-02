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
	Hex, err := strconv.ParseInt(s, 16, 64)
	Num := ""
	if err == nil {
		Num = strconv.FormatInt(Hex, 10)
	}
	return Num
}
func BinToStrDecimal(s string) string {
	bin, err := strconv.ParseInt(s, 2, 64)
	Num := ""
	if err == nil {
		Num = strconv.FormatInt(bin, 10)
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
		str += LastWord
	}
	return str
}
func ModifyPrevWords(f func(s string) string, slcStr, slcAvoid []string, Index, TotalWords int) {
	Count := 0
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
func DevideStrPunctuations(s string) string {
	strResult := ""
	strTemp := ""
	slcPunctuations := []rune{',', '.', '!', '?', ':', ';'}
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
func IsStrContainsOnly(str string, slcRunes []rune) bool {
	for _, r := range str {
		if !IsRuneIn(r, slcRunes) {
			return false
		}
	}
	return true
}
func slcRuneToslcString(slcRune []rune) []string {
	slcStr := []string{}
	for _, r := range slcRune {
		slcStr = append(slcStr, string(r))
	}
	return slcStr
}
func ManipulateSlcString(slcString []string) string {
	if len(slcString) < 1 {
		return ""
	}
	RepWith := ":##:"
	slc1Options := []string{"(cap)", "(up)", "(low)", "(hex)", "(bin)", RepWith}
	slc2Options := []string{"(cap", "(up", "(low"}
	slcVowels := []rune{'a', 'e', 'i', 'o', 'u'}
	slcPunctuations := []rune{',', '.', '!', '?', ':', ';'}
	slcStrAvoid := slcRuneToslcString(slcPunctuations)
	slcStrAvoid = append(slcStrAvoid, RepWith)
	slcResult := []string(slcString)
	CurrWord := ""
	NextWord := ""
	ModifyWordsNum := 1
	Index := 0
	for i, s := range slcString {
		if s == RepWith {
			continue
		}
		CurrWord = s
		ModifyWordsNum = 1
		if IsStrIn(CurrWord, slc2Options) {
			if i >= len(slcString)-2 {
				break
			}
			NextWord = slcString[i+2]
			NextWordLen := len(NextWord) - 1
			if NextWord[NextWordLen] != ')' {
				continue
			}
			NextWord = NextWord[:NextWordLen]
			n, err := strconv.Atoi(NextWord)
			if err != nil {
				continue
			}
			//slcResult[i] = RepWith
			slcResult[i+1] = RepWith
			slcResult[i+2] = RepWith
			ModifyWordsNum = n
		} else if CurrWord == "a" || CurrWord == "A" {
			NextWord = slcString[i+1]
			if IsRuneIn(rune(NextWord[0]), slcVowels) {
				slcResult[i] += "n"
			}
			continue
		} else if !IsStrIn(CurrWord, slc1Options) {
			Index = i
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
	return strResult
}
func ReadInputContent() (fileContent string) {
	Args := os.Args[1:]
	if len(Args) != 2 {
		return ""
	}
	FileContent, ReadFileErr := os.ReadFile(Args[0])
	if ReadFileErr != nil {
		return ""
	}
	return string(FileContent)
}
func GoReloaded() {
	FileContent := ReadInputContent()
	if FileContent == "" {
		return
	}
	DataResult := DevideStrPunctuations(FileContent)
	slcData := strings.Fields(DataResult)
	DataResult = ManipulateSlcString(slcData)
	os.WriteFile("result.txt", []byte(DataResult), 0644)
}
func main() {
	GoReloaded()
}
