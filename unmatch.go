package piscine

func Unmatch(a []int) int {
	count := make(map[int]int)
	for _, v := range a {
		count[v]++
	}
	for k, v := range count {
		if v%2 != 0 {
			return k
		}
	}
	return -1
}
