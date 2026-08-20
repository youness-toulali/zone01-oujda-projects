package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	Args := os.Args
	if len(Args) < 2 {
		return
	}
	Num := 0
	Difference := 0
	StartIndex := 1
	if Args[1] == "--upper" {
		Difference = 32
		StartIndex++
	}
	for i := StartIndex; i < len(Args); i++ {
		if len(Args[i]) > 2 || len(Args[i]) == 0 {
			z01.PrintRune(' ')
		} else {
			for _, v := range Args[i] {
				Num = Num*10 + int(v-48)
			}
			if Num >= 1 && Num <= 26+Difference {
				z01.PrintRune(rune(Num + 96 - Difference))
			} else {
				z01.PrintRune(' ')
			}
			Num = 0
		}
	}
	z01.PrintRune('\n')
}
