package piscine

func PodiumPosition(podium [][]string) [][]string {
	n := len(podium)
	for i := 1; i < n; i++ {
		for j := 0; j < n-i; j++ {
			if podium[j][0] > podium[j+1][0] {
				podium[j][0], podium[j+1][0] = podium[j+1][0], podium[j][0]
			}
		}
	}
	return podium
}
