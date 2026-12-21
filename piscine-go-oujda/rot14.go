package piscine

func Rot14(s string) string {
	strRot14 := ""
	Char := 'n'
	for _, c := range s {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			strRot14 += string(c)
		} else {
			if (c+14 > 'z') || (c+14 > 'Z' && c < 'a') {
				if c <= 'Z' {
					Char = (c + 13) - 'Z' + 'A'
				} else {
					Char = (c + 13) - 'z' + 'a'
				}
			} else {
				Char = c + 14
			}
			strRot14 += string(Char)
		}
	}
	return strRot14
}
