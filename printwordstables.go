package piscine

import "github.com/01-edu/z01"

func SplitWhiteSpaces(s string) []string {
	mySlice := []string{}
	var str string
	for _, c := range s {
		if c == ' ' || c == '\n' || c == '\t' {
			if str != "" {
				mySlice = append(mySlice, str)
				str = ""
			}
		} else {
			str += string(c)
		}
	}
	if str != "" {
		mySlice = append(mySlice, str)
	}
	return mySlice
}

func PrintWordsTables(a []string) {
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(a[i]); j++ {
			z01.PrintRune(rune(a[i][j]))
		}
		z01.PrintRune('\n')
	}
}
