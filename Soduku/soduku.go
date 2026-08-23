package soduku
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
	for i, v := range Matrix {
		for j := 0; j < len(v); j++ {
			if v[i] != 0 && Matrix[j][i] != 0 {
				if v[i] == Matrix[j][i] && i != j {
					return false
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

func IsValidBox(Matrix [9][9]byte) bool {

	for rowBox := 0; rowBox < 9; rowBox += 3 {
		for i := 0; i < 9; i += 3 {
			for j := 0; j < 2; j++ {
				for k := 0; k < 2; k++ {
					if Matrix[rowBox][i] == Matrix[j+1+i][k+1+i] && Matrix[rowBox][i] != 0 {
						return false
					}
				}
			}
		}
	}
	return true
}

func FillSoduku(Matrix [9][9]byte, Num byte) [9][9]byte {
	var TempMatrix [9][9]byte
	//var OriginalMatrix [9][9]byte
	TempMatrix = Matrix
	//OriginalMatrix = Matrix
	if Num > 9 {
		Num = 1
	}
	ValidCols := false
	ValidRows := false
	ValidBox := false
	for i, v := range Matrix {
		for j := 0; j < 9; j++ {
			for nb := 1; nb <= 9; nb++ {
				if v[j] != 0 {
					break
				}
				Matrix[i][j] = byte(nb)
				ValidCols = IsValidSodukuCols(Matrix)
				ValidRows = IsValidSodukuRows(Matrix)
				ValidBox = IsValidBox(Matrix)
				if ValidCols && ValidRows && ValidBox {
					TempMatrix[i][j] = byte(nb)
					break
				} //else if nb == 9 {
				//TempMatrix[i][j] = 0
				//}

			}
		}
	}
	return TempMatrix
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
	SodukuTable = FillSoduku(SodukuTable, 0)

	PrintSoduku(SodukuTable)
}

func main() {
	StartSoduku()

}
