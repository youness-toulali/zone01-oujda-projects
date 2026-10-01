package main

import (
	"os"
	"strconv"
	"strings"
)

func ToLower(s string) string {
	if len(s) < 1 {
		return ""
	}
	strToLower := []rune(s)
	for i, v := range s {
		if v >= 'A' && v <= 'Z' {
			strToLower[i] = rune(s[i] + 32)
		}
	}
	return string(strToLower)
}
func ToUpper(s string) string {
	if len(s) < 1 {
		return ""
	}
	strToUpper := []rune(s)
	for i, v := range s {
		if v >= 'a' && v <= 'z' {
			strToUpper[i] = rune(s[i] - 32)
		}
	}
	return string(strToUpper)
}
func Capitalize(s string) string {
	if len(s) < 1 {
		return ""
	}
	strCapitalize := []rune(s)
	for i, v := range s {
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
		}
	}
	return string(strCapitalize)
}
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
func Join(strs []string, sep string) string {
	str := ""
	for i := 0; i < len(strs)-1; i++ {
		str += strs[i] + sep
	}
	str += strs[len(strs)-1]
	return str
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
func ModifyPrevWords(f func(s string) string, slcStr []string, from, to int) {
	for i := from; i < to; i++ {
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
func ManipulateWord(str string, slcIn []string) bool {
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
func StrPunctuationsFormat(s string) string {
	strResult := ""
	strTemp := ""
	slcPunctuations := []rune{',', '.', '!', '?', ':', ';'}
	for i, r := range s {
		if r == ' ' {
			strTemp += string(r)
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
func IsStrContainsOnly(str string, slcRunes []rune) bool {
	for _, r := range str {
		if !IsRuneIn(r, slcRunes) {
			return false
		}
	}
	return true
}
func ManipulateSlcString(slcString []string) string {
	if len(slcString) < 1 {
		return ""
	}
	RepWith := ":##:"
	slc1Options := []string{"(cap)", "(up)", "(low)", "(hex)", "(bin)", RepWith}
	slc2Options := []string{"(cap,", "(up,", "(low,"}
	slcVowels := []rune{'a', 'e', 'i', 'o', 'u'}
	slcPunctuations := []rune{',', '.', '!', '?', ':', ';'}
	slcResult := []string(slcString)
	PrevWord := ""
	CurrWord := ""
	NextWord := ""
	NextWordNum := ""
	from := 0
	Index := 0
	CountPunctuations := 0
	for i, s := range slcString {
		if s == RepWith {
			continue
		}
		CurrWord = s
		if IsStrIn(CurrWord, slc2Options) {
			slcResult[i] = RepWith
			if i >= len(slcString)-1 {
				break
			}
			NextWord = slcString[i+1]
			NextWordNum = ""
			j := 0
			for j < len(NextWord) {
				if NextWord[j] == ')' {
					if j < len(NextWord)-1 {
						slcResult[i+1] = NextWord[j+1:]
					} else {
						slcResult[i+1] = RepWith
					}
					break
				}
				NextWordNum += string(NextWord[j])
				j++
			}
			n, err := strconv.Atoi(NextWordNum)
			if err != nil {
				continue
			}
			from = Index - n + 1
			if from < 0 {
				from = 0
			}
		} else if CurrWord == "a" || CurrWord == "A" {
			NextWord = slcString[i+1]
			if IsRuneIn(rune(NextWord[0]), slcVowels) {
				slcResult[i] += "n"
			}
			continue
		} else if !IsStrIn(CurrWord, slc1Options) {
			if IsStrContainsOnly(CurrWord, slcPunctuations) {
				CountPunctuations++
			}
			Index = i - CountPunctuations
			//CountPunctuations = 0
			continue
		}
		//Index -= CountPunctuations
		slcResult[i] = RepWith
		if i == 0 {
			continue
		}
		if slcResult[i-1] != RepWith {
			Index = i - 1 - CountPunctuations
		}
		CountPunctuations = 0
		PrevWord = slcString[Index]
		switch CurrWord {
		case "(cap)":
			slcResult[Index] = Capitalize(PrevWord)
		case "(up)":
			slcResult[Index] = ToUpper(PrevWord)
		case "(low)":
			slcResult[Index] = ToLower(PrevWord)
		case "(hex)":
			Hex, err := strconv.ParseInt(PrevWord, 16, 64)
			if err == nil {
				Num := strconv.FormatInt(Hex, 10)
				slcResult[Index] = Num
			}
		case "(bin)":
			bin, err := strconv.ParseInt(PrevWord, 2, 64)
			if err == nil {
				Num := strconv.FormatInt(bin, 10)
				slcResult[Index] = Num
			}
		case "(cap,":
			ModifyPrevWords(Capitalize, slcResult, from, Index+1)
		case "(up,":
			ModifyPrevWords(ToUpper, slcResult, from, Index+1)
		case "(low,":
			ModifyPrevWords(ToLower, slcResult, from, Index+1)
		}
	}
	strResult := JoinWithFilter(slcResult, " ", RepWith)
	//strResult = strings.TrimSpace(strResult)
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
	//DataResult := StrPunctuationsFormat(string(FileContent))
	slcData := strings.Fields(string(FileContent))
	DataResult := ManipulateSlcString(slcData)
	DataResult = StrPunctuationsFormat(DataResult)
	os.WriteFile("result.txt", []byte(DataResult), 0644)
}
func main() {
	GoReloaded()
}
