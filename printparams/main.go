package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Args := os.Args
	for _, arg := range Args {
		for i := 0; i < len(arg); i++ {
			z01.PrintRune(rune(arg[i]))
		}
		z01.PrintRune('\n')
	}
}
