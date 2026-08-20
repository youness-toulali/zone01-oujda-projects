package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Args := os.Args
	for index := 1; index < len(Args); index++ {
		for i := 0; i < len(Args[index]); i++ {
			z01.PrintRune(rune(Args[index][i]))
		}
		z01.PrintRune('\n')
	}
}
