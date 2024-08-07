package piscine

func CollatzCountdown(start int) int {
	end := start
	for end != 1 {
		if end%2 == 0 {
			end /= 2
		} else {
			end = end*3 + 1
		}
	}
	return end
}
