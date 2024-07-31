package piscine

func isLower(r rune) bool {
	return r >= 97 && r <= 122
}

func isUpper(r rune) bool {
	return r >= 65 && r <= 90
}

func isNum(r rune) bool {
	return r >= 48 && r <= 53
}

func isAlfa(r rune) bool {
	return (r >= 65 && r <= 90) || (r >= 97 && r <= 122) || (r >= 48 && r <= 57)
}

func Capitalize(s string) string {
	str_to_rune := []rune(s)

	if isAlfa(str_to_rune[0]) {
		if isLower(str_to_rune[0]) {
			if !isNum(str_to_rune[0]) {
				str_to_rune[0] -= 32
			}
		}
	}

	for i := 1; i < len(s); i++ {
		if isAlfa(str_to_rune[i]) {
			if !isAlfa(str_to_rune[i-1]) {
				if isLower(str_to_rune[i]) {
					if !isNum(str_to_rune[i]) {
						str_to_rune[i] -= 32
					}
				}
			} else if isUpper(str_to_rune[i]) {
				str_to_rune[i] += 32
			}
		}
	}

	return string(str_to_rune)
}
