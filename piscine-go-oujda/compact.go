package piscine

func Compact(ptr *[]string) int {
	slcPtr := []string{}
	for _, s := range *ptr {
		if s == "" {
			continue
		} else {
			slcPtr = append(slcPtr, s)
		}
	}
	*ptr = slcPtr
	return len(slcPtr)
}
