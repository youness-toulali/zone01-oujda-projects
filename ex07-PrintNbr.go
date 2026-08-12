package main

import (
	"github.com/01-edu/z01"
)

func PrintNbr(num int) {
	var MaxNum bool = false
	if num < 0 {
		if num == -9223372036854775808 {
			num = 9223372036854775807
			MaxNum = true
		} else {
			num = num * -1
		}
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

	if MaxNum == true {
		arrRemainder[0] = (arrRemainder[0] + 1)
	}

	for i := len(arrRemainder) - 1; i >= 0; i-- {
		z01.PrintRune(rune(arrRemainder[i] + '0'))
	}

}
