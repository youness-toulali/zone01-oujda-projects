package piscine

func DivMod(a int, b int, div *int, mod *int) {
	DivResult := a / b
	*div = DivResult

	ModResult := a % b
	*mod = ModResult
}
