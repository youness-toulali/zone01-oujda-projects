package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	for ch := 0; ch < len(s); ch++ {
		if s[ch] == '\\' && ch+1 < len(s) {
			if s[ch] == 'n' {
				z01.PrintRune('\n')
			} else {
				z01.PrintRune(rune(s[ch]))
			}
		} else {
			z01.PrintRune(rune(s[ch]))
		}
	}
	//z01.PrintRune('\n')
}
