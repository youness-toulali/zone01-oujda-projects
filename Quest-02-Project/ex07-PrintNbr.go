package main

import (
	"github.com/01-edu/z01"
)

func PrintNbr(num int) {
	if num < 0 {
		num = num * -1
		z01.PrintRune('-')
	}

	if num < 10 {
		z01.PrintRune(rune(num + '0'))
		return
	}

	var arrRemainder []int

	for num > 0 {
		arrRemainder = append(arrRemainder, num%10)
		num /= 10
	}

	for i := len(arrRemainder) - 1; i >= 0; i-- {
		z01.PrintRune(rune(arrRemainder[i] + '0'))
	}

}

func main() {

	PrintNbr(6)

	z01.PrintRune('\n')
}
