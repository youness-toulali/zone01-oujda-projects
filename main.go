package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var mpColors = map[string]string{
	"reset":   "\033[0m",
	"black":   "\033[30m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[37m",
	"orange":  "\033[38;2;255;165;0m",
}

func getRuneLine(slcFileLines []string, runeByte byte, line byte) string {

	if runeByte < 32 || runeByte > 126 {
		return ""
	}
	str := slcFileLines[(int(runeByte-32)*8)+int(line)]

	return str
}

func AsciiArtColor(colorCode string, str []string) string {
	strsLen := len(str)
	if strsLen != 1 && strsLen != 2 {
		return ""
	}
	resetColor := mpColors["reset"]
	if strsLen == 1 {
		return colorCode + "\n" + AsciiArt(str[0]) + resetColor + "\n"
	} else if str[0] == str[1] || !strings.Contains(str[1], str[0]) {
		return colorCode + "\n" + AsciiArt(str[1]) + resetColor + "\n"
	} else if len(str[0]) >= len(str[1]) {
		return AsciiArt(str[1])
	}
	slcGraphicFileContent, errGetFileLines := getFileLines("graphicalFiles/standard.txt")
	if errGetFileLines != nil {
		return ""
	}
	strSubStr := strings.ReplaceAll(str[0], "\\n", "\n")
	strStr := strings.ReplaceAll(str[1], "\\n", "\n")
	findStrIndexes := findStrInStr(strSubStr, strStr, '\n')
	slcStr := []rune(strStr)
	strLen := len(slcStr) - 1
	findStrIndexesLen := len(findStrIndexes) - 1
	strRunesLine := ""
	slcResult := []string{}
	//fmt.Println(findStrIndexes)
	for o := byte(0); o <= 7; o++ {
		i := 0
		saveIndex := 0
		slcResultIndex := 0
		strRunesLine = ""
		for i <= strLen {
			if slcStr[i] == '\n' {
				if o == 0 {
					if strRunesLine != "" {
						slcResult = append(slcResult, strRunesLine+"\n")
						strRunesLine = ""
					} else {
						slcResult = append(slcResult, "\n")
					}
				} else {
					if strRunesLine != "" {
						strRunesLine += "\n"
						slcResult[slcResultIndex] += strRunesLine
						strRunesLine = ""
					}
					slcResultIndex++
				}
				if saveIndex <= findStrIndexesLen {
					if i == findStrIndexes[saveIndex][0] {
						saveIndex++
					}
				}
				//continue
			} else {
				if saveIndex <= findStrIndexesLen {
					if i >= findStrIndexes[saveIndex][0] && i < findStrIndexes[saveIndex][1] {
						strRunesLine += colorCode
						strRunesLine += getRuneLine(slcGraphicFileContent, byte(slcStr[i]), o)
						if i+1 == findStrIndexes[saveIndex][1] {
							strRunesLine += resetColor
							saveIndex++
						}
					} else {
						strRunesLine += getRuneLine(slcGraphicFileContent, byte(slcStr[i]), o)
					}
				} else {
					strRunesLine += getRuneLine(slcGraphicFileContent, byte(slcStr[i]), o)
				}
			}
			i++
		}
		if strRunesLine != "" {
			if o == 0 {
				slcResult = append(slcResult, strRunesLine+"\n")

			} else {
				slcResult[slcResultIndex] += strRunesLine + "\n"
			}
			strRunesLine = ""
		}
	}
	if slcStr[strLen] == '\n' {
		slcResult = append(slcResult, "\n")
	}
	return strings.Join(slcResult, "")
}

func generateColorCodeFromRGBNumbers(slc []byte) (colorCode string, err error) {
	if len(slc) != 3 {
		err = errors.New("")
		return "s", err
	}
	colorCode = fmt.Sprintf("\033[38;2;%d;%d;%dm", int(slc[0]), int(slc[1]), int(slc[2]))
	return colorCode, nil
}
func getColorCode(strColor string) (colorCode string, err error) {
	strColor = strings.ToLower(strColor)
	color, isExist := mpColors[strColor]
	if isExist {
		return color, err
	}
	slcNum := []int{}
	if strColor[:3] == "rgb" {
		slcNum = getNumbersBetweenbrackets(strColor[3:], '(', ')', ',')
		if len(slcNum) != 3 {
			err = errors.New("error: Incorrect format\nUsage EX: go run . --color=rgb(222, 99, 22) \"some\" \"something\"")
			return colorCode, err
		}
	} else if strColor[0] == '#' {
		if len(strColor) != 7 {
			err = errors.New("error: Incorrect format\nUsage EX: go run . --color=#abcdef \"some\" \"something\"")
			return colorCode, err
		}
		strColor = strColor[1:]
		for i := 0; i < 6; i += 2 {
			hexNum, hexErr := strconv.ParseInt(strColor[i:i+2], 16, 16)
			if hexErr != nil {
				return colorCode, hexErr
			}
			slcNum = append(slcNum, int(hexNum))
		}
	} else {
		err = errors.New("Usage: go run . [OPTION] [STRING]\nEX: go run . --color=<color> <substring to be colored> \"something\"")
		return colorCode, err
	}
	colorCode, err = generateColorCodeFromRGBNumbers((slcIntToSlcByte(slcNum)))
	return colorCode, err
}
func IsValidFlagColor(str string) bool {
	if len(str) < 8 {
		return false
	}
	if strings.ToLower(str[:8]) != "--color=" {
		return false
	}
	return true
}

func getColorCodeAndStringsFromArguments() ([]string, error) {
	Args := os.Args[1:]
	argsLen := len(Args)
	ErrorFound := false

	if argsLen != 2 && argsLen != 3 {
		ErrorFound = true
	} else if !IsValidFlagColor(Args[0]) {
		ErrorFound = true
	}
	if ErrorFound {
		return nil, errors.New("Usage: go run . [OPTION] [STRING]\n\nEX: go run . --color=<color> <substring to be colored> \"something\"")
	}
	slcResult := []string{}
	strColor := Args[0][8:]
	colorCode, err := getColorCode(strColor)
	if err != nil {
		return nil, err
	}
	if argsLen == 2 {
		slcResult = append(slcResult, colorCode, Args[1])
		return slcResult, nil
	}
	slcResult = append(slcResult, colorCode, Args[1], Args[2])
	return slcResult, nil
}

func main() {
	slcStr, err := getColorCodeAndStringsFromArguments()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(AsciiArtColor(slcStr[0], slcStr[1:]))
}
