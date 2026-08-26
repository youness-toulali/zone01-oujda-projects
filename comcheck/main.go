package main

import (
	"fmt"
	"os"
)

func IsStrInSlc(slc []string, slcStr []string) bool {
	for _, s := range slc {
		for _, s2 := range slcStr {
			if s == s2 {
				return true
			}
		}
	}
	return false
}

func main() {
	Args := os.Args[1:]
	slcStr := []string{"galaxy", "galaxy 01", "01"}
	if IsStrInSlc(Args, slcStr) {
		fmt.Println("Alert!!!")
	}
}
