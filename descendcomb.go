package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for i := '9'; i >= '0'; i-- {
		for j := '9'; j >= '0'; j-- {
			if i == '0' && j == '0' {
				z01.PrintRune(i)
				z01.PrintRune(j)
				break
			}
			z01.PrintRune(i)
			z01.PrintRune(j)
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
	}
}
