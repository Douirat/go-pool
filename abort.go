package piscine

func Abort(a, b, c, d, e int) int {
	args := []int{a, b, c, d, e}

	for i := 1; i < len(args); i++ {
		if args[i] > args[i-1] {
			args[i], args[i-1] = args[i-1], args[i]
			i = 0
		}
	}

	return args[2]
}
