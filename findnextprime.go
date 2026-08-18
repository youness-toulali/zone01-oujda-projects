package piscine

func FindNextPrime(nb int) int {
	if nb < 2 {
		return 0
	}
	IsPrime := true
	for num := 2; num < nb; num++ {
		if nb%num == 0 {
			IsPrime = false
			break
		}
	}
	if IsPrime == false {
		return FindNextPrime(nb + 1)
	}
	return nb
}
