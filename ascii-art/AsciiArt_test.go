package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// this func take command as string , return output, err
func ExecuteCommand(StrCmd string) (string, error) {
	cmd := exec.Command("sh", "-c", StrCmd)
	Output, err := cmd.CombinedOutput()
	return string(Output), err
}
func TestAsciiArt(test *testing.T) {
	strData := "SaLam ALikum"
	StrCmd := "go run . '" + strData + "' | cat -e"
	Result := AsciiArt(strData)
	Expected, err := ExecuteCommand(StrCmd)
	if err != nil {
		fmt.Println("-------[command error !!]-------")
		os.Exit(1)
	}
	Result = strings.ReplaceAll(Result, "\n", "$\n")
	if Result != Expected {
		test.Errorf("\n\nexpected:\n'\n%s\n'\n\ngot:\n'\n%s\n'", Expected, Result)
	} else {
		fmt.Println(Expected)
	}
}
