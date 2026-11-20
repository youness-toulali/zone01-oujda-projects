package main

func Average(slcInt []int) (avg int) {
	avg = (sumSlcInt(slcInt) / len(slcInt))
	return avg
}
