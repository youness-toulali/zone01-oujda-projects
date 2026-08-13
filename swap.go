package piscine

func Swap(a *int, b *int) {
	Temp := *a
	*a = *b
	*b = Temp

}
