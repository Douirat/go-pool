package piscine

func Unmatch(a []int) int {
    // Create a map to count occurrences of each number
    countMap := make(map[int]int)
    
    // Count each number's occurrences
    for _, num := range a {
        countMap[num]++
    }
    
    // Find the number with an odd count
    for num, count := range countMap {
        if count%2 != 0 {
            return num
        }
    }
    
    // If all numbers have even counts, return -1
    return -1
}
