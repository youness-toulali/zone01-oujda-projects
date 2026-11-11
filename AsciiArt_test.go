package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// this func take command as string , return output, err
func ExecuteCommand(StrCmd string) (string, error) {
	cmd := exec.Command("sh", "-c", StrCmd)
	Output, err := cmd.CombinedOutput()
	return string(Output), err
}

var slcColorsTypes = [][]string{
	slcAnsiColors, slcRgbColors, slcHexColors,
}
var slcAnsiColors = []string{"reset", "black", "red", "green", "yellow", "blue", "magenta", "cyan", "white", "orange"}
var slcRgbColors = []string{
	"rgb(222, 211, 2)",   // Warm Yellow
	"rgb(255, 0, 0)",     // Pure Red
	"rgb(0, 255, 0)",     // Pure Green
	"rgb(0, 0, 255)",     // Pure Blue
	"rgb(255, 165, 0)",   // Orange
	"rgb(128, 0, 128)",   // Purple
	"rgb(0, 255, 255)",   // Cyan
	"rgb(255, 192, 203)", // Pink
	"rgb(255, 255, 255)", // White
	"rgb(0, 0, 0)",       // Black
}
var slcHexColors = []string{
	"#ff0000", // Red
	"#00ff00", // Green
	"#0000ff", // Blue
	"#ffff00", // Yellow
	"#ffa500", // Orange
	"#800080", // Purple
	"#00ffff", // Cyan
	"#ffc0cb", // Pink
	"#ffffff", // White
	"#000000", // Black
}

func TestAsciiArt(test *testing.T) {
	testArgs := flag.Args()
	if len(testArgs) != 2 {
		fmt.Print("\n===> Two arguments is required for test.\nex: go test -args \"SubStr\" \"StrWithSubStr\"\n\n\n")
		fmt.Print(AsciiArtColorTest([]string{"", "--color=green", "SubStr", "StrWithSubStr"}))
		os.Exit(1)
	}
	strSubString := testArgs[0]
	strString := testArgs[1]
	strColor := "--color="
	slcArgs := []string{"", strColor, strSubString, strString}
	countPass := 0
	countFail := 0
	for i := 0; i < len(slcColorsTypes); i++ {
		for j := 0; j < len(slcColorsTypes[i]); j++ {
			strColor = "--color=" + slcColorsTypes[i][j]
			slcArgs[1] = strColor
			strData := fmt.Sprintf("'%s' '%s' '%s'", strColor, strSubString, strString)
			StrCmd := "go run . " + strData
			Result := AsciiArtColorTest(slcArgs)
			Expected, err := ExecuteCommand(StrCmd)
			if err != nil {
				fmt.Println("-------[command error !!]-------\n", err.Error())
				os.Exit(1)
			}
			if Result != Expected {
				test.Errorf("\n\nexpected:\n'\n%s\n'\n\ngot:\n'\n%s\n'", Expected, Result)
				countFail++
			} else {
				fmt.Printf("\n%s\n%s\n", strColor, Expected)
				countPass++
			}
		}
	}
	fmt.Println("-------------------------")
	fmt.Printf("Total PASS = %d\nTotal FAIL = %d\n", countPass, countFail)
	fmt.Println("-------------------------")
}
