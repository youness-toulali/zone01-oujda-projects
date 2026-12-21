package piscine

func CountIf(f func(string) bool, tab []string) int {
	Counter := 0
	for _, s := range tab {
		if f(s) {
			Counter++
		}
	}
	return Counter
}
