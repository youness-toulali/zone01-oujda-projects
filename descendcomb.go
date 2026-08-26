package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for i := 9; i >= 0; i-- {
		for j := 9; j >= 1; j-- {
			for k := i; k >= 0; k-- {
				for l := 8; l >= 0; l-- {
					if i <= k && j <= l {
						continue
					}
					z01.PrintRune(rune(i + '0'))
					z01.PrintRune(rune(j + '0'))
					z01.PrintRune(' ')
					z01.PrintRune(rune(k + '0'))
					z01.PrintRune(rune(l + '0'))
					if j != 1 || i != 0 || k != 0 || l != 0 {
						z01.PrintRune(',')
						z01.PrintRune(' ')
					}
				}
			}
		}
	}
}
