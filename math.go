package main

func Average(slc []float64) (avg float64) {
	avg = (sumSlcFloat64(slc)) / float64(len(slc))
	return avg
}
