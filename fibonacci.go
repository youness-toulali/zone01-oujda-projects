package piscine

func Fibonacci(index int) int {
	if index < 0 {
		return -1
	}
	if index == 2 {
		return 1
	}
	return 1 + Fibonacci(index-1)
}
