package piscine

func PodiumPosition(podium [][]string) [][]string {
	for i := 1; i < len(podium); i++ {
		if podium[i][0][0] < podium[i-1][0][0] {
			podium[i-1], podium[i] = podium[i], podium[i-1]
			i = 0
		}
	}
	return podium
}
