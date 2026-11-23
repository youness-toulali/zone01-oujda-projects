package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func checkArgs(args []string) error {
	if len(args) != 1 {
		return errors.New("--> Only one argument accepted")
	} else if !(strings.HasSuffix(args[0], "txt")) {
		return errors.New("--> Only txt file accepted")
	}
	return nil
}

func mathSkills(args []string) {
	errArgs := checkArgs(args)
	if errArgs != nil {
		fmt.Println(errArgs)
		return
	}
	slcFileLines, errFileLines := getFileLines(args[0])
	if errFileLines != nil {
		fmt.Println(errFileLines)
		return
	}
	slcNumbers, errSlcNumbers := slcStrToSlcFloat64(slcFileLines)
	if errSlcNumbers != nil {
		fmt.Println(errSlcNumbers)
		return
	}
	fmt.Printf("Average: %v\n", Round(Average(slcNumbers)))
	fmt.Printf("Median: %v\n", Round(Median(slcNumbers)))
}

func main() {
	mathSkills(os.Args[1:])
}
