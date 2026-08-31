package piscine

import "github.com/01-edu/z01"

func FillMatrixWithFalse(mtrx *[8][8]bool) {
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			mtrx[i][j] = false
		}
	}
}

func IsValidRow(mtrx [8][8]bool, row byte) bool {
	for i := byte(0); i < 8; i++ {
		if mtrx[row][i] == true {
			return false
		}
	}
	return true
}

func IsValidCol(mtrx [8][8]bool, col byte) bool {
	for j := byte(0); j < 8; j++ {
		if mtrx[j][col] == true {
			return false
		}
	}
	return true
}

func IsValidPlace(mtrx [8][8]bool, row byte, col byte) bool {
	Strt := byte(0)
	ColIndx := byte(0)
	Limit := byte(8)
	if row > col {
		Strt = row - col + 1
	} else if col > row {
		Strt = 0
		ColIndx = col - row + 1
		Limit = 8 - ColIndx
	}

	for i := Strt; i < Limit; i++ {
		//for j := byte(0); j < 8; j++ {
		if mtrx[i][ColIndx] == true {
			return false
		}
		ColIndx++
		//}
	}
	return true
}

func EightQueensSolution(mtrx *[8][8]bool) bool {
	Counter := byte(0)
	for i := byte(0); i < 8; i++ {
		if !IsValidRow(*mtrx, i) {
			continue
		}
		for j := byte(0); j < 8; j++ {
			if !IsValidRow(*mtrx, j) {
			} else if !IsValidPlace(*mtrx, i, j) {
			} else {
				mtrx[i][j] = true
				Counter++
				break
			}
		}
	}
	if Counter != 8 {
		return false
	}
	return true
}

func PrintEQ(mtrx [8][8]bool) {
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			if mtrx[i][j] == true {
				z01.PrintRune(rune(j + 1 + '0'))
			} else {
				z01.PrintRune(rune('0'))
			}
			z01.PrintRune(' ')
		}
		z01.PrintRune('\n')
	}
}

func EightQueens() {
	Matrix := [8][8]bool{}
	FillMatrixWithFalse(&Matrix)
	EightQueensSolution(&Matrix)
	PrintEQ(Matrix)
}
