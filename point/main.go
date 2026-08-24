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
	PrintNbr(nb / 10)
	z01.PrintRune(rune(nb%10 + 48))
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func setPoint(ptr *points) {
	ptr.x = 12357
	ptr.y = 344244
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
