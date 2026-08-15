package piscine

import "github.com/01-edu/z01"

func QuadA(x, y int) {
	if x < 1 || y < 1 {
		return
	}
	for col := 1; col <= y; col++ {
		for row := 1; row <= x; row++ {
			if col > 1 && col < y {
				if row == 1 || row == x {
					z01.PrintRune('|')
				} else {
					z01.PrintRune(' ')
				}

			} else if row == 1 || row == x {
				z01.PrintRune('o')
			} else {
				z01.PrintRune('-')
			}
		}
		z01.PrintRune('\n')
	}
}
