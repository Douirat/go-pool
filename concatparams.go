package piscine

func ConcatParams(args []string) string {
	fin_str := ""
	for i := 0; i < len(args); i++ {
		if i == len(args)-1 {
			fin_str += args[i]
		} else {
			fin_str += args[i] + "\n"
		}
	}
	return fin_str
}
