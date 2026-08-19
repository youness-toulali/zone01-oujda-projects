package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 10 {
		z01.PrintRune(rune(n + 48))
	}
	Num := n
	for Num > 0 {
		Remainder := Num % 10
		z01.PrintRune(rune(Remainder + 48))
		Num /= 10
	}
}
