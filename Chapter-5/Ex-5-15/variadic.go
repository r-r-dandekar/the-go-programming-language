package main

import (
	"fmt"
	"log"
)

func main() {
	s := []int{1, 5, 2, 0, 4}
	// s := []int{}
	fmt.Printf("Min of %v : %v\n", s, minSafe(s[0], s[1:]...))
	fmt.Printf("Max of %v : %v\n", s, max(s...))
}

func max(vals ...int) int {
	if len(vals) == 0 {
		log.Fatal("max: no arguments provided")
	}
	maxVal := vals[0]
	for _, val := range vals[1:] {
		if val > maxVal {
			maxVal = val
		}
	}
	return maxVal
}
func min(vals ...int) int {
	if len(vals) == 0 {
		log.Fatal("min: no arguments provided")
	}
	minVal := vals[0]
	for _, val := range vals[1:] {
		if val < minVal {
			minVal = val
		}
	}
	return minVal
}

func maxSafe(first int, vals ...int) int {
	maxVal := first
	for _, val := range vals {
		if val > maxVal {
			maxVal = val
		}
	}
	return maxVal
}

func minSafe(first int, vals ...int) int {
	minVal := first
	for _, val := range vals {
		if val < minVal {
			minVal = val
		}
	}
	return minVal
}
