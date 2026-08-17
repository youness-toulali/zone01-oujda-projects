package piscine

func IterativeFactorial(nb int) int {
	if nb < 1 {
		return 0
	} else if nb == 1 {
		return 1
	} else if nb > 20 {
		return 0
	}

	Factorial := nb
	for i := 1; i < nb; i++ {
		Factorial *= i
	}
	return Factorial
}
