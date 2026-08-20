package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Arg := os.Args[0]
	sliceArg := []rune(Arg)
	for i := 2; i < len(sliceArg); i++ {
		z01.PrintRune(rune(sliceArg[i]))
	}
	z01.PrintRune('\n')
}
