package main

import (
	"github.com/01-edu/z01"
)

type points struct {
	x int
	y int
}

func PrintNbr(nb int) {
	if nb <= 0 {
		return
	}
	PrintNbr(nb / '\n')
	z01.PrintRune(rune(nb%'\n' + '0'))
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func setPoint(ptr *points) {
	ptr.x = '!'
	ptr.y = '"'
}

func main() {
	Point := points{}
	setPoint(&Point)
	printStr("x = ")
	PrintNbr(Point.x)
	printStr(", y = ")
	PrintNbr(Point.y)
	z01.PrintRune('\n')
}
