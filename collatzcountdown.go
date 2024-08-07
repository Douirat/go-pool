package piscine

func CollatzCountdown(start int) int {
	end := start
	count := 0
	for end != 1 {
		count++
		if end%2 == 0 {
			end /= 2
		} else {
			end = end*3 + 1
		}
	}
	return count
}
