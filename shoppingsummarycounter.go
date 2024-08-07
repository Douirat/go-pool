package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	sub_str := ""

	for _, v := range str {
		if v == ' ' {
			if sub_str != "" {
				summary[sub_str]++
			}
			sub_str = ""
		} else {
			sub_str += string(v)
		}
	}
	if sub_str != "" {
		summary[sub_str]++
	}

	return summary
}
