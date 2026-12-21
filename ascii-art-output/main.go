package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func startAsciiArtOutput(args []string) error {
	argsLen := len(args)
	if argsLen == 0 {
		return errors.New("\nUsage: go run . [OPTION] [STRING] [BANNER]\nEX: go run . --output=<fileName.txt> something standard\n")
	}
	fileName := args[0]
	switch argsLen {
	case 1:
		fmt.Println(AsciiArtOutput(fileName, "standard"))
	default:
		bannerStyle := "standard"
		if argsLen > 2 {
			bannerStyle = args[2]
		}
		if len(fileName) < 9 {
			return fmt.Errorf("\ninvalid option ! (%s)", fileName)
		} else if fileName[:9] == "--output=" {
			if !strings.HasSuffix(fileName, "txt") {
				return errors.New("file output most be a txt")
			} else if len(fileName[9:]) < 5 {
				return errors.New("file name most be not empty")
			} else {
				fileName = fileName[9:]
				err := os.WriteFile(fileName, []byte(AsciiArtOutput(args[1], bannerStyle)), 0644)
				return err
			}
		}
	}
	return nil
}
func main() {
	err := startAsciiArtOutput(os.Args[1:])
	if err != nil {
		fmt.Println(err)
	}
}
