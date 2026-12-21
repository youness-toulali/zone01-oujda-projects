package piscine

import "github.com/01-edu/z01"

func QuadA(x, y int) {
	
	if x < 1 || y < 1 {
		return
	}

	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			if row > 1 && row < y {
				if col == 1 || col == x {
					z01.PrintRune('|')
				} else {
					z01.PrintRune(' ')
				}

			} else if col == 1 || col == x {
				z01.PrintRune('o')
			} else {
				z01.PrintRune('-')
			}
		}
		z01.PrintRune('\n')
	}
}
