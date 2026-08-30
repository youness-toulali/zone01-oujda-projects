package main

import (
	"fmt"
	"io"
	"os"
)

func getStdinWidth(str string) int {
	for i, c := range str {
		if c == '\n' {
			return i
		}
	}
	return 0
}

func getStdinHeight(str string) int {
	Count := 0
	for _, c := range str {
		if c == '\n' {
			Count++
		}
	}
	return Count
}
func getQuadName(str string, x int, y int) []string {
	if len(str) < 1 {
		return nil
	}
	quadsNames := []string{"quadA", "quadB", "quadC", "quadD", "quadE"}
	slc := []string{}
	quadsForms := []string{"o-o| |o-o", "/*\\* *\\*/", "ABAB BCBC", "ABCB BABC", "ABCB BCBA"}
	IsValidForm := true

	Col := 0
	Row := 1
	Indx := 0
	for i := 0; i < len(quadsForms); i++ {
		IsValidForm = true
		Row = 1
		Col = 0
		Indx = 0
		for j := 0; j < len(str)-1; j++ {
			if str[j] == '\n' {
				Row++
				if Row != y {
					Indx = 3
				} else if Row == y {
					Indx = 6
				}
				Col = 0
				continue
			}

			if Col == 0 {
				if str[j] != quadsForms[i][Indx] {
					IsValidForm = false
					break
				}
			} else if Col == 1 && Col != x-1 {
				if str[j] != quadsForms[i][1+Indx] {
					IsValidForm = false
					break
				}
			} else if Col == x-1 {
				if str[j] != quadsForms[i][2+Indx] {
					IsValidForm = false
					break
				}
			}
			Col++
		}
		if IsValidForm {
			slc = append(slc, quadsNames[i])
			if quadsNames[i] == "quadA" || quadsNames[i] == "quadB" {
				return slc
			}
		}
	}
	return slc
}

func quadChecker() {
	str, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("Not a quad function")
		return
	}
	strRslt := string(str)
	Width := getStdinWidth(strRslt)
	Height := getStdinHeight(strRslt)
	if Width < 1 || Height < 1 {
		fmt.Println("Not a quad function")
		return
	}
	slcQuadesNames := getQuadName(strRslt, Width, Height)
	if len(slcQuadesNames) < 1 {
		fmt.Println("Not a quad function")
		return
	}
	for i, s := range slcQuadesNames {
		if i > 0 {
			fmt.Printf(" || ")
		}
		fmt.Printf("[%s] ", s)
		fmt.Printf("[%v] [%v]", Width, Height)
	}
	fmt.Println()
}

func main() {
	quadChecker()
}
