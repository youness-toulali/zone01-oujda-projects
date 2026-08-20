package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Arg := os.Args[0]
	for i := 0; i < len(Arg); i++ {
		z01.PrintRune(rune(Arg[i]))
	}
	z01.PrintRune('\n')
}
