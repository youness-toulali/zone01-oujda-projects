package helper

import "math"

func StandardDeviation(slc []float64) float64 {
	return math.Sqrt(Variance(slc))
}
func Variance(slc []float64) (result float64) {
	if len(slc) == 0 {
		return 0.0
	}
	avg := Average(slc)
	num := 0.0
	for _, v := range slc {
		num = (v - avg)
		result += (num * num)
	}
	return (result / float64(len(slc)))
}
func Median(slc []float64) float64 {
	sorted := SortSlcFloat64(slc, true)
	slcLen := len(sorted)
	middle := slcLen / 2
	if slcLen%2 != 0 {
		return sorted[middle]
	}
	result := (sorted[middle-1] + sorted[middle]) / 2
	return result
}
func Average(slc []float64) (avg float64) {
	avg = (SumSlcFloat64(slc)) / float64(len(slc))
	return avg
}
func Round(num float64) float64 {
	if num != num {
		return num
	}
	sign := 1.0
	if num < 0 {
		num *= -1
		sign = -1.0
	}
	if num >= 1<<52 { //1 << 52 = 2^52 = 4503599627370496
		return num * sign
	}
	whole := float64(uint64(num))
	diff := num - whole
	if diff >= 0.5 {
		return (whole + 1) * sign
	}
	return whole * sign
}
