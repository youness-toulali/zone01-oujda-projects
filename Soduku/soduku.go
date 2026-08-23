package main

import (
	"fmt"
	"os"
)

func PrintSoduku(Matrix [9][9]byte) {
	for _, v := range Matrix {
		for j := 0; j < len(v); j++ {
			fmt.Print(v[j])
			fmt.Print(" ")
		}
		fmt.Print("\n")
	}
}

func ConvertSlcStrToMatrix(SlcStr []string) [9][9]byte {
	var Matrix [9][9]byte
	for i, v := range SlcStr {
		for j := 0; j < 9; j++ {
			if v[j] == '.' {
				Matrix[i][j] = 0
			} else {
				Matrix[i][j] = (v[j] - 48)
			}
		}
	}
	return Matrix
}

func IsValidSodukuRows(Matrix [9][9]byte) bool {
	for _, v := range Matrix {
		for j := 0; j < len(v); j++ {
			for k := j + 1; k < len(v); k++ {
				if v[j] == 0 {
					break
				}
				if v[k] != 0 {
					if v[j] == v[k] {
						return false
					}
				}
			}
		}
	}
	return true
}

func IsValidSodukuCols(Matrix [9][9]byte) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			for k := j + 1; k < 9; k++ {
				if Matrix[j][i] != 0 && Matrix[k][i] != 0 {
					if Matrix[j][i] == Matrix[k][i] && k != j {
						return false
					}
				}
			}
		}
	}
	return true
}

func IsValidSodukuDigits(slcStr []string) bool {
	for _, v := range slcStr {
		for j := 0; j < len(v); j++ {
			if v[j] != '.' && (v[j] < '0' || v[j] > '9') {
				return false
			}
		}
	}
	return true
}

func IsValidSodukuStrings(slcStr []string) bool {
	if len(slcStr) != 9 {
		return false
	}
	for _, v := range slcStr {
		if len(v) != 9 {
			return false
		}
	}
	return true
}

func ScanSodukuRowsAndCols(Matrix *[9][9]byte) {
	for _, v := range Matrix {
		for j := 0; j < len(v); j++ {

		}
	}
}

func IsValidBox(Matrix [9][9]byte, Row int, Col int, nb byte) bool {

	RowStrt, ColStrt := 0, 0

	RowStrt = (Row / 3) * 3
	ColStrt = (Col / 3) * 3

	for row := 0; row <= 2; row++ {
		for col := 0; col <= 2; col++ {
			if nb == Matrix[RowStrt+row][ColStrt+col] {
				return false
			}
		}
	}

	return true
}

func FillSoduku(Matrix [9][9]byte) ([9][9]byte, bool) {
	ValidCols := false
	ValidRows := false
	ValidBox := false
	for i, v := range Matrix {
		for j := 0; j < 9; j++ {
			if v[j] == 0 {
				for nb := byte(1); nb <= 9; nb++ {
					Matrix[i][j] = nb
					ValidCols = IsValidSodukuCols(Matrix)
					if ValidCols {
						ValidRows = IsValidSodukuRows(Matrix)
						if ValidRows {
							Matrix[i][j] = 0
							ValidBox = IsValidBox(Matrix, i, j, nb)
							if ValidBox == true {
								Matrix[i][j] = byte(nb)
								aMatrix, Result := FillSoduku(Matrix)
								if Result {
									return aMatrix, true
								}
							}
						}
					}
					Matrix[i][j] = 0
				}
				return Matrix, false

			}
		}
	}
	return Matrix, true
}

func StartSoduku() {
	Args := os.Args
	SodukuStrings := Args[1:]

	if !IsValidSodukuStrings(SodukuStrings) {
		fmt.Println("Error")
		return
	}
	if !(IsValidSodukuDigits(SodukuStrings)) {
		fmt.Println("Error")
		return
	}

	var SodukuTable [9][9]byte
	SodukuTable = ConvertSlcStrToMatrix(SodukuStrings)

	if !(IsValidSodukuCols(SodukuTable)) {
		fmt.Println("Error")
		return
	}
	if !(IsValidSodukuRows(SodukuTable)) {
		fmt.Println("Error")
		return
	}
	IsSodukuFilled := false
	SodukuTable, IsSodukuFilled = FillSoduku(SodukuTable)
	if IsSodukuFilled == false {
		fmt.Println(" soduku filled wrong ")
	}

	PrintSoduku(SodukuTable)
}

func main() {
	StartSoduku()
}
