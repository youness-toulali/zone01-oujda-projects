package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func Cat(FilesNames []string) {
	for _, s := range FilesNames {
		Text, error := os.ReadFile(s)
		if error != nil {
			printStr("ERROR: " + error.Error())
			if len(FilesNames) == 1 {
				z01.PrintRune('\n')
				os.Exit(1)
			}
		} else {
			printStr(string(Text))
		}
	}
}

func main() {
	lengthOfArg := len(os.Args[1:])
	if lengthOfArg == 0 {
		io.Copy(os.Stdin, os.Stdout)
		//printStr("Hello\nHello\n^C")
		return
	}

	FilesNames := os.Args[1:]
	Cat(FilesNames)
}
