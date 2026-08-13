package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	for ch := 0; ch < len(s); ch++ {
		z01.PrintRune(rune(s[ch]))
	}
	z01.PrintRune('\n')
}
