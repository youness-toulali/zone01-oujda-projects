package piscine

func Join(strs []string, sep string) string {
	str := ""
	for i := 0; i < len(strs)-1; i++ {

		str += strs[i] + sep
	}
	str += strs[len(strs)-1]
	return str
}
