package piscine

func DescendAppendRange(max, min int) []int {
	range_slide := []int{}
	if max <= min {
		return range_slide
	}
	for i := max; i > min; i-- {
		range_slide = append(range_slide, i)
	}
	return range_slide
}
