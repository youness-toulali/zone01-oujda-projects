package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}
	if n < 10 {
		z01.PrintRune(rune(n + 48))
	}
	Num := n
	var arrNum []int
	for Num > 0 {
		Remainder := Num % 10
		arrNum = append(arrNum, Remainder)
		Num /= 10
	}
	for i := 0; i < len(arrNum); i++ {
		for j := i + 1; j < len(arrNum); j++ {
			if arrNum[i] > arrNum[j] {
				arrNum[i], arrNum[j] = arrNum[j], arrNum[i]
			}
		}
	}
	for i := 0; i < len(arrNum); i++ {
		z01.PrintRune(rune(arrNum[i] + 48))
	}

}
