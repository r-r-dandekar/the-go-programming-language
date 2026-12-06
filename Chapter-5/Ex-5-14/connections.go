package main

import "fmt"

var towns = map[string]map[string]bool{
	"A": {
		"B": true,
		"D": true,
		"E": true,
	},
	"B": {
		"A": true,
		"C": true,
	},
	"C": {
		"B": true,
		"D": true,
	},
	"D": {
		"A": true,
		"C": true,
		"F": true,
	},
	"E": {
		"A": true,
	},
	"F": {
		"D": true,
		"G": true,
	},
	"G": {
		"F": true,
	},
}

func main() {
	degrees := connectionDegrees("A", 2)
	for k, v := range degrees {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func connectionDegrees(start string, maxDegree int) map[string]int {
	degrees := make(map[string]int)
	currentDegree := 1

	degrees[start] = -1 // sentinel, later set to zero

	addNeighbours := func(item string) []string {
		neighbours := []string{}
		if currentDegree > maxDegree {
			return neighbours
		}
		for k := range towns[item] {
			if degrees[k] == 0 {
				degrees[k] = currentDegree
				neighbours = append(neighbours, k)
			}
		}
		return neighbours
	}
	incDegree := func() {
		currentDegree++
	}
	breadthFirst(addNeighbours, []string{start}, incDegree)

	degrees[start] = 0
	return degrees
}

func breadthFirst(explore func(item string) []string, worklist []string, nextLayer func()) {
	seen := make(map[string]bool)
	for len(worklist) > 0 {
		items := worklist
		worklist = nil
		for _, item := range items {
			if !seen[item] {
				seen[item] = true
				worklist = append(worklist, explore(item)...)
			}
		}
		if nextLayer != nil {
			nextLayer()
		}
	}
}
