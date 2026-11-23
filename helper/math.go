package main

func Median(slc []float64) float64 {
	sorted := sortSlcFloat64(slc, true)
	slcLen := len(sorted)
	middle := slcLen / 2
	if slcLen%2 != 0 {
		return sorted[middle]
	}
	result := (sorted[middle-1] + sorted[middle]) / 2
	return result
}
func Average(slc []float64) (avg float64) {
	avg = (sumSlcFloat64(slc)) / float64(len(slc))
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
