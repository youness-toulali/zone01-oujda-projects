package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func PrintFileText(FileName string) {
	Text, error := os.ReadFile(FileName)
	if error != nil {
		return
	}
	printStr(string(Text))
}

func main() {
	lengthOfArg := len(os.Args[1:])

	if lengthOfArg == 0 {
		printStr("File name missing")
		return
	} else if lengthOfArg > 1 {
		printStr("Too many arguments")
		return
	}
	aFile := os.Args[1]
	PrintFileText(aFile)
}
