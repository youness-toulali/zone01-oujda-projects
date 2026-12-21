package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Args := os.Args

	for i := 1; i < len(Args); i++ {
		for j := i + 1; j < len(Args); j++ {
			if Args[i] > Args[j] {
				Args[i], Args[j] = Args[j], Args[i]
			}
		}
	}
	for index := 1; index < len(Args); index++ {
		for i := 0; i < len(Args[index]); i++ {
			z01.PrintRune(rune(Args[index][i]))
		}
		z01.PrintRune('\n')
	}
}
