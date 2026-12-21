package piscine

func ShoppingListSort(slice []string) []string {
	slc := []string(slice)
	for i, w := range slice {
		for j := 0; j < len(slice); j++ {
			if len(w) < len(slice[j]) {
				slc[i], slc[j] = slc[j], slc[i]
			}
		}
	}
	return slc
}
