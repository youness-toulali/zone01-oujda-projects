package main

import (
	"fmt"
	"os"
)

func GetStrFromArguments() string {
	Args := os.Args[1:]
	if len(Args) != 1 {
		fmt.Println("err: (only one Argument is accepted.)")
		return ""
	}
	return string(Args[0])
}

func main() {
	str := GetStrFromArguments()
	fmt.Print(AsciiArt(str))
}
