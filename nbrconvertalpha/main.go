package main

import (
	"os"
)

// Make sure of the size of the emput:
func isEmpty(s []string) bool {
	return len(s) == 0
}

// If the first element of the array indicates that the comming should be upper caeses

// A function to convert an ASCII to integer:
func Atoi(s string) int {
	run_str := []rune(s)
	x := 0
	y := 1
	for i := 0; i < len(run_str); i++ {
		if int(run_str[i]) >= 48 && int(run_str[i]) <= 57 {
			x = x*10 + (int(run_str[i]) - 48)
		} else if int(run_str[i]) == 45 && x == 0 {
			y = -1
		}
	}
	return x * y
}

// A function to transform a rune to an rune:
func intToAlfa(args []string, is_upper bool) []rune {
	size := len(args)
	arr := make([]int, size)
	rune_arr := make([]rune, size)

	var ai int
	for i := 0; i < len(arr); i++ {
		ai = Atoi(args[i])
		arr[i] = ai
	}

	for j := 0; j < size; j++ {
		if !(is_upper) {
			rune_arr[j] = rune((65 + 31) + arr[j])
		} else {
			rune_arr[j] = rune((97 - (33)) + arr[j])
		}
	}

	return rune_arr
}

// Is upper case:
func isUpper(arguments []string) bool {
	return arguments[0] == "--upper"
}

// A function to display the result:
func Display(Runes []rune) {
	for _, v := range Runes {
		if int(v) >= 97 && int(v) <= 122 || int(v) >= 65 && int(v) <= 90 {
			os.Stdout.Write([]byte{byte(v)})
		} else {
			os.Stdout.Write([]byte{byte(32)})
		}
	}
	os.Stdout.Write([]byte{'\n'})
}

func main() {
	args := os.Args[1:]
	if !(isEmpty(args)) {
		is_upper := isUpper(args)
		var senctence []rune
		if isUpper(args) {
			senctence = intToAlfa(args[1:], is_upper)
		} else {
			senctence = intToAlfa(args, is_upper)
		}
		Display(senctence)
	} else {
		return
	}
}
