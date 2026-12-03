package main

func average(scores []int) float64 {
	var avg float64
	for _, value := range scores {
		avg += float64(value) / float64(len(scores))
	}
	return avg
}

func countPassing(scores []int) int {
	var count int
	for _, value := range scores {
		if value >= 60 {
			count++
		}
	}
	return count
}
