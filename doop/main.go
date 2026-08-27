package main

import (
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

func IsOpCorrect(op string) bool {
	if op != "+" && op != "-" && op != "/" && op != "%" && op != "*" {
		return false
	}
	return true
}

func StrToInt(str string) int {
	Num := 0
	IsNegative := 1
	if str[0] == '-' {
		IsNegative = -1
	}
	for _, r := range str {
		if r < '0' || r > '9' {
			continue
		}
		Num = Num*10 + int(byte(r)-48)
	}
	return (Num * IsNegative)
}

func IntToStr(nb int) string {
	strSign := ""
	if nb < 0 {
		nb *= -1
		strSign = "-"
	}
	Str := string(rune(nb%10 + 48))
	if nb <= 9 {
		return Str
	}
	return strSign + IntToStr(nb/10) + Str
}

func Calcule(a, b int, op string) int {
	switch op {
	case "+", "\"+\"":
		return a + b
	case "-", "\"-\"":
		return a - b
	case "*", "\"*\"":
		return a * b
	case "/", "\"/\"":
		return a / b
	case "%", "\"%\"":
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
			os.Stdout.Write([]byte("No " + OpName + " by 0\n"))
			return
		}
	}
	if !IsOpCorrect(Args[1]) {
		return
	}
	if StrToInt(Args[0]) >= 9223372036854775807 || StrToInt(Args[0]) <= -9223372036854775808 {
		return
	} else if StrToInt(Args[2]) >= 9223372036854775807 || StrToInt(Args[2]) <= -9223372036854775808 {
		return
	}
	Result := Calcule(StrToInt(Args[0]), StrToInt(Args[2]), Args[1])
	ResultStr := IntToStr(Result)
	os.Stdout.Write([]byte(ResultStr + "\n"))
}

func main() {
	doop()
}
