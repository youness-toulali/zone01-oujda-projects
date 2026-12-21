package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Args := os.Args

	for i := len(Args) - 1; i > 0; i-- {
		for j := 0; j < len(Args[i]); j++ {
			z01.PrintRune(rune(Args[i][j]))
		}
		z01.PrintRune('\n')
	}
}
