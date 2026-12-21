package piscine

func IsPrime(nb int) bool {
	if nb < 2 {
		return false
	}
	for num := 2; num < nb; num++ {
		if nb%num == 0 {
			return false
		}
	}
	return true
}
