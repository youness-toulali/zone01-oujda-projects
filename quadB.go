package piscine

import "github.com/01-edu/z01"

func QuadB(x, y int) {

	if x < 1 || y < 1 {
		return
	}

	Char1 := '/'
	Char2 := '\\'

	for col := 1; col <= y; col++ {

		if col == y && col > 1 {
			Char1 = '\\'
			Char2 = '/'
		}

		for row := 1; row <= x; row++ {
			if col == 1 || col == y {
				if row == 1 {
					z01.PrintRune(Char1)
				} else if row == x {
					z01.PrintRune(Char2)
				} else {
					z01.PrintRune('*')
				}
			} else {
				if row == 1 || row == x {
					z01.PrintRune('*')
				} else {
					z01.PrintRune(' ')
				}
			}
		}
		z01.PrintRune('\n')
	}
}
