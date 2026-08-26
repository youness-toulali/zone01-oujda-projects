package main

import (
	"fmt"
	"os"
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
	fmt.Println(Result)

}

func main() {
	doop()
}
