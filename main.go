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
	for i := 0; i < len(strs)-1; i++ {
		if strs[i] == Filter {
			continue
		}
		str += strs[i] + sep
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
func IsRuneIn(aRune rune, slcIn []rune) bool {
	for _, r := range slcIn {
		if r == aRune {
			return true
		}
	}
	return false
}
func FormatStrPunctuations(s string) string {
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
func ManipulateSlcString(slcString []string) string {
	if len(slcString) < 1 {
		return ""
	}
	slc1Options := []string{"(cap)", "(up)", "(low)", "(hex)", "(bin)"}
	slc2Options := []string{"(cap,", "(up,", "(low,"}
	slcVowels := []rune{'a', 'e', 'i', 'o', 'u'}
	slcResult := []string(slcString)
	PrevWord := ""
	CurrWord := ""
	NextWord := ""
	NextWordNum := ""
	RepWith := ":##:"
	from := 0

	for i := 1; i < len(slcString); i++ {
		PrevWord = slcString[i-1]
		CurrWord = slcString[i]
		if IsStrIn(CurrWord, slc2Options) {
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
						//NextWord = ""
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
			from = i - n
			if from < 0 {
				from = 0
			}
		} else if CurrWord == "a" || CurrWord == "A" {
			if i == len(slcString)-1 {
				break
			}
			NextWord = slcString[i+1]
			if IsRuneIn(rune(NextWord[0]), slcVowels) {
				slcResult[i] += "n"
				continue
			}
		} else if !IsStrIn(CurrWord, slc1Options) {
			continue
		}
		switch CurrWord {
		case "(cap)":
			slcResult[i-1] = Capitalize(PrevWord)
		case "(up)":
			slcResult[i-1] = ToUpper(PrevWord)
		case "(low)":
			slcResult[i-1] = ToLower(PrevWord)
		case "(hex)":
			Hex, err := strconv.ParseInt(strings.TrimSpace(PrevWord), 16, 64)
			if err == nil {
				Num := strconv.FormatInt(Hex, 10)
				slcResult[i-1] = Num
			}
		case "(bin)":
			bin, err := strconv.ParseInt(PrevWord, 2, 64)
			if err == nil {
				Num := strconv.FormatInt(bin, 10)
				slcResult[i-1] = Num
			}
		case "(cap,":
			ModifyPrevWords(Capitalize, slcResult, from, i)
		case "(up,":
			ModifyPrevWords(ToUpper, slcResult, from, i)
		case "(low,":
			ModifyPrevWords(ToLower, slcResult, from, i)
		}
		slcResult[i] = RepWith
	}
	strResult := JoinWithFilter(slcResult, " ", RepWith)
	strResult = FormatStrPunctuations(strResult)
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
	slcData := Split(string(FileContent), " ")
	DataResult := ManipulateSlcString(slcData)
	os.WriteFile("result.txt", []byte(DataResult), 0644)
}

func main() {
	GoReloaded()
}
