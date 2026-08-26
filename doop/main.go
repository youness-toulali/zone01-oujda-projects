package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func OperatorName(op string) string {
	switch op {
	case "/":
		return "division"
	case "%":
		return "modulo"
	}
	return ""
}

func StrToInt(str string) int {
	Num := 0
	for _, r := range str {
		if r < '0' || r > '9' {
			continue
		}
		Num = Num*10 + int(byte(r)-48)
	}
	return Num
}

func IntToStr(nb int) string {
	Str := string(rune(nb%10 + 48))
	if nb <= 9 {
		return Str
	}
	return IntToStr(nb/10) + Str
}

func PrinStr(str string) {
	for _, r := range str {
		z01.PrintRune(r)
	}
}

func Calcule(a, b int, op string) int {
	switch op {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		return a / b
	case "%":
		return a % b
	}
	return 0
}

func doop() {
	Args := os.Args[1:]
	if len(Args) <= 2 {
		return
	}
	if StrToInt(Args[0]) == 0 {
		return
	} else if StrToInt(Args[2]) == 0 {
		OpName := OperatorName(Args[1])
		if OpName == "division" || OpName == "modulo" {
			fmt.Printf("No %s by 0\n", OpName)
			return
		}
	}
	Result := Calcule(StrToInt(Args[0]), StrToInt(Args[2]), Args[1])
	PrinStr(IntToStr(Result))
	z01.PrintRune('\n')
}

func main() {
	doop()
}
