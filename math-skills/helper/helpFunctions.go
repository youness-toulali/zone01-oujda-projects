package helper

import (
	"bufio"
	"os"
	"strconv"
)

func CopySlcF64(slcF64 []float64) (slc []float64) {
	slc = make([]float64, 0, len(slcF64))
	for _, n := range slcF64 {
		slc = append(slc, n)
	}
	return slc
}
func SortSlcFloat64(slcF64 []float64, fromSmall bool) (slc []float64) {
	slc = CopySlcF64(slcF64)
	slcLen := len(slc)
	for i := 0; i < slcLen; i++ {
		for j := i + 1; j < slcLen; j++ {
			if (slc[i] > slc[j] && fromSmall) || (slc[i] < slc[j] && !fromSmall) {
				slc[i], slc[j] = slc[j], slc[i]
			}
		}
	}
	return slc
}
func SumSlcInt(slcInt []int) (sum int) {
	for _, n := range slcInt {
		sum += n
	}
	return sum
}
func SumSlcFloat64(slc []float64) (sum float64) {
	for _, n := range slc {
		sum += n
	}
	return sum
}
func SlcStrToSlcFloat64(slcStr []string) (slcFloat64 []float64, err error) {
	num := float64(0)
	for _, s := range slcStr {
		num, err = strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, err
		}
		slcFloat64 = append(slcFloat64, num)
	}
	return slcFloat64, nil
}
func SlcStrToSlcInt(slcStr []string) (slcInt []int, err error) {
	num := 0
	for _, s := range slcStr {
		num, err = strconv.Atoi(s)
		if err != nil {
			return nil, err
		}
		slcInt = append(slcInt, num)
	}
	return slcInt, nil
}
func GetFileLines(path string) (slcFileLines []string, err error) {
	fileLines, fileLinesErr := os.Open(path)
	if fileLinesErr != nil {
		///fmt.Println(fileLinesErr)
		return nil, fileLinesErr
	}
	defer fileLines.Close()

	scanner := bufio.NewScanner(fileLines)
	if scanner.Err() != nil {
		return nil, scanner.Err()
	}

	for scanner.Scan() {
		if scanner.Text() == "" {
			continue
		}
		slcFileLines = append(slcFileLines, scanner.Text())
	}
	return slcFileLines, nil
}
func isStrIn(str string, slc []string) bool {
	for _, s := range slc {
		if s == str {
			return true
		}
	}
	return false
}
func isIntBetween(num, from, to int) bool {
	return num <= to && num >= from
}
func findStrInStr(subStr, str string, split rune) (indexes [][]int) {
	slcSubStr := []rune(subStr)
	slcStr := []rune(str)
	slcSubStrLen := len(slcSubStr) - 1
	slcStrLen := len(slcStr) - 1
	slcSplitAt := []int{}
	for i := 0; i <= slcStrLen; i++ {
		for j, rSubStr := range slcSubStr {
			if j+i > slcStrLen {
				break
			}
			if slcStr[i+j] != rSubStr {
				break
			} else if j == slcSubStrLen {
				if rSubStr == split {
					slcSplitAt = append(slcSplitAt, j)
					//continue
				}
				if len(slcSplitAt) > 0 {
					index := 0
					k := 0
					for k <= slcSubStrLen {
						if slcSplitAt[index] == k {
							indexes = append(indexes, []int{k + i, k + i + 1})
							k++
							index++
							if index == len(slcSplitAt) {
								indexes = append(indexes, []int{k + i, j + i + 1})
								break
							}

						} else {
							prevIndex := k
							for slcSplitAt[index] != k && k <= slcSubStrLen {
								k++
							}
							indexes = append(indexes, []int{prevIndex + i, k + i})
						}
					}
				} else {
					indexes = append(indexes, []int{i, j + i + 1})
				}
				i += j
			} else if rSubStr == split {
				slcSplitAt = append(slcSplitAt, j)
				//indexes = append(indexes, nil)
			}
		}
	}
	return indexes
}

func getNumbersBetweenbrackets(str string, bracketOpen, bracketClose, sep rune) (slcNum []int) {
	if len(str) < 2 {
		return nil
	}
	slcStr := []rune(str)
	strLen := len(slcStr) - 1
	if slcStr[0] != bracketOpen || slcStr[strLen] != bracketClose {
		return nil
	}
	Num := 0
	for i := 1; i < strLen; i++ {
		for slcStr[i] != sep {
			if slcStr[i] <= '9' && slcStr[i] >= '0' {
				Num = (Num * 10) + int(slcStr[i]-'0')
			}
			i++
			if i >= strLen {
				break
			}
		}
		slcNum = append(slcNum, Num)
		Num = 0
	}
	return slcNum
}
func numToString(num int) (strNum string) {
	var sign = '+'
	if num < 0 {
		sign = '-'
		num *= -1
	}
	digit := byte(0)
	for num > 0 {
		digit = byte(num%10) + 48
		//num %= 10
		num /= 10
		strNum = string(digit) + strNum
	}
	return string(sign) + strNum
}
func slcIntToSlcByte(slc []int) (slcByte []byte) {
	i := 0
	for i < len(slc) {
		if slc[i] < 1 {
			slcByte = append(slcByte, 0)
		} else if slc[i] > 255 {
			slcByte = append(slcByte, 255)
		} else {
			slcByte = append(slcByte, byte(slc[i]))
		}
		i++
	}
	return slcByte
}
func hexToNum(str string) (int64, error) {
	num, err := strconv.ParseInt(str, 16, 64)
	if err != nil {
		return num, err
	}
	return num, err
}

// beta
func SplitIndexes(slcIndexes [][]int) (slcResult [][][]int) {
	slcTemp := [][]int{}
	for _, slc := range slcIndexes {
		if len(slc) == 2 {
			slcResult = append(slcResult, slcTemp)
			slcTemp = append(slcTemp, slc)
		} else {
			if len(slcTemp) < 1 {
				continue
			}
			slcResult = append(slcResult, slcTemp)
			slcTemp = nil
		}
	}
	if len(slcTemp) > 0 {
		slcResult = append(slcResult, slcTemp)
		slcTemp = nil
	}
	return slcResult
}
func SumSlcByte(slc []byte) (result int) {
	for _, r := range slc {
		result += int(r)
	}
	return result
}
