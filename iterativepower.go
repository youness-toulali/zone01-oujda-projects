package piscine

func IterativePower(nb int, power int) int {
	if nb < 1 {
		return 0
	} else if nb == 1 || power == 0 {
		return 1
	} else if power < 0 {
		return nb
	}
	NumPower := nb
	for i := 1; i < power; i++ {
		NumPower *= nb
	}
	return NumPower
}
