package main

import (
	"fmt"
	"os"
)

func StrToInt(s string) int {
	Num := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			continue
		}
		Num = Num*10 + int(byte(c)-48)
	}
	return Num
}

func PrintFilesContent(FilesNames []string, nb int) bool {
	IsNoErr := true
	for i, s := range FilesNames {
		Text, error := os.ReadFile(s)

		if error == nil {

			if len(FilesNames) > 1 {
				if i > 0 {
					fmt.Printf("\n")
				}
				fmt.Printf("==> %s%s", s, " <==\n")
			}
			if len(Text) < nb {
				nb = len(Text)
			}
			fmt.Printf("%s", Text[len(Text)-nb:])

		} else {

			fmt.Printf("%v\n", error.Error())
			IsNoErr = false
		}
		//fmt.Printf("\n")
	}
	return IsNoErr

}

func Tail() bool {
	Args := os.Args[1:]

	if len(Args) <= 2 {
		os.Exit(1)
	} else if Args[1][0] == '-' {
		os.Exit(2)
	} else if Args[0] != "-c" {
		os.Exit(3)
	}
	nb := StrToInt(Args[1])
	Args = Args[2:]

	return PrintFilesContent(Args, nb)
}

func main() {

	if !Tail() {
		fmt.Print("")
	}
}
