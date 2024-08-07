package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	myMap := make(map[string]int)
	mySlice := strToSlice(str)
	for i := 0; i < len(mySlice); i++ {
		myMap[mySlice[i]]++
	}
	return myMap
}

func strToSlice(str string) []string {
	slice := []string{}
	s := ""
	for _, c := range str {
		if c == ' ' {
			slice = append(slice, s)
			s = ""
		} else {
			s += string(c)
		}
	}
	slice = append(slice, s)
	return slice
}
