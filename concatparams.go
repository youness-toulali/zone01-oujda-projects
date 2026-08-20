package piscine

func ConcatParams(args []string) string {
	strConcat := ""

	for i := 0; i < len(args)-1; i++ {
		strConcat += args[i] + "\n"
	}
	strConcat += args[len(args)-1]
	return strConcat
}
