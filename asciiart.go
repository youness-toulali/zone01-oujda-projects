package main

import (
	"os"
)

func FormatStrNewLines(str string) []rune {
	if len(str) <= 1 {
		return []rune(str)
	}
	slcRunes := []rune(str)
	slcResult := []rune{}
	slcRunesLen := len(slcRunes) - 1
	for i := 0; i < slcRunesLen; i++ {
		if slcRunes[i] == '\\' && slcRunes[i+1] == 'n' {
			slcRunes[i] = '\n'
			slcResult = append(slcResult, slcRunes[i])
			i++
			continue
		}

		slcResult = append(slcResult, slcRunes[i])
	}
	if slcRunes[slcRunesLen-1] != '\n' {
		slcResult = append(slcResult, slcRunes[slcRunesLen])
	}
	return slcResult
}
func ConvertSlcTo2DSlcRune(slc []rune, sep rune) [][]rune {
	slcTemp := []rune{}
	slc2DResult := [][]rune{}
	SepFound := true
	for _, r := range slc {
		if r == sep {
			slc2DResult = append(slc2DResult, slcTemp)
			if SepFound == false {
				slc2DResult = append(slc2DResult, nil)
			}
			slcTemp = nil
			SepFound = true
			continue
		}
		SepFound = false
		slcTemp = append(slcTemp, r)
	}
	if SepFound == false {
		slc2DResult = append(slc2DResult, slcTemp)
	}
	return slc2DResult
}

func StringToGraphic(strData, GraphicFilePath string) (strResult string) {
	slcGraphicFileContent, err := getFileLines(GraphicFilePath)
	if err != nil {
		return
	}
	slcData := FormatStrNewLines(strData)
	strSaveRunesGraphic := ""
	GraphicRuneIndex := 0
	slc2DRunes := ConvertSlcTo2DSlcRune(slcData, '\n')
	slc2DRunesLen := len(slc2DRunes) - 1
	Count := 0
	for o, slcRunes := range slc2DRunes {
		if len(slcRunes) == 0 {
			if strSaveRunesGraphic == "" {
				strSaveRunesGraphic += "\n"
				continue
			}
			Count++
			if o < slc2DRunesLen {
				if slc2DRunes[o+1] != nil && strSaveRunesGraphic != "\n" {
					Count--
				}
			}
			continue
		}
		for Count > 0 {
			strSaveRunesGraphic += "\n"
			Count--

		}
		Count = 0
		for i := 0; i <= 7; i++ {
			for _, r := range slcRunes {
				if r < 32 || r > 126 {
					continue
				}
				GraphicRuneIndex = int(byte(r)-32) * 8
				strSaveRunesGraphic += slcGraphicFileContent[GraphicRuneIndex+i]
			}
			strSaveRunesGraphic += "\n"
		}
	}
	for Count > 0 {
		strSaveRunesGraphic += "\n"
		Count--
	}
	return strSaveRunesGraphic
}
func AsciiArt(strData string) string {
	if len(strData) < 1 {
		return ""
	}
	FilesFolder := "graphicalFiles/"
	slcGraphicalFiles := []string{"standard.txt", "shadow.txt", "thinkertoy.txt"}
	FileNumber := byte(0)
	if FileNumber >= byte(len(slcGraphicalFiles)) {
		os.Exit(1)
	}
	GraphicFile := FilesFolder + slcGraphicalFiles[FileNumber]
	strResult := StringToGraphic(strData, GraphicFile)
	return strResult
}
