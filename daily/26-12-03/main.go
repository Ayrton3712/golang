package main

import "fmt"

func main() {
	scores := []int{82, 55, 94, 71}

	fmt.Printf("Average: %.2f\n", average(scores))
	fmt.Printf("Passing students: %d", countPassing(scores))
}
