package piscine

func CollatzCountdown(start int) int {
	Counter := 0
	for start > 1 {
		if start%2 == 0 {
			start /= 2
		} else {
			start = start*3 + 1
		}
		Counter++
	}
	if start <= 0 {
		return -1
	}
	return Counter
}
