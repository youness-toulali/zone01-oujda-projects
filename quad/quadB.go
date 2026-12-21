package piscine

import "github.com/01-edu/z01"

func QuadB(x, y int) {
	if x < 1 || y < 1 {
		return
	}

	Char1 := '/'
	Char2 := '\\'

	for row := 1; row <= y; row++ {

		if row == y && row > 1 {
			Char1 = '\\'
			Char2 = '/'
		}

		for col := 1; col <= x; col++ {
			if row == 1 || row == y {
				if col == 1 {
					z01.PrintRune(Char1)
				} else if col == x {
					z01.PrintRune(Char2)
				} else {
					z01.PrintRune('*')
				}
			} else {
				if col == 1 || col == x {
					z01.PrintRune('*')
				} else {
					z01.PrintRune(' ')
				}
			}
		}
		z01.PrintRune('\n')
	}
}
