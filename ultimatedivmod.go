package piscine

func UltimateDivMod(a *int, b *int) {
	DivResult := *a / *b
	ModResult := *a % *b

	*a = DivResult
	*b = ModResult
}
