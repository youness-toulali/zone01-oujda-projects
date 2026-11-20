package main

func Average(slc []float64) (avg float64) {
	avg = (sumSlcFloat64(slc)) / float64(len(slc))
	return avg
}
func Round(num float64) int64 {
	sign := int64(1)
	if num < 0 {
		num *= -1
		sign = -1
	}
	result := int64(num)
	diff := (num - float64(result))
	if diff >= 0.5 {
		return (result + 1) * sign
	}
	return result * sign
}
