package main

import (
	"fmt"
)

// prereqs maps computer science courses to their prerequisites.
var prereqs = map[string]map[string]bool{
	"algorithms":     {"data structures": true},
	"calculus":       {"linear algebra": true},
	"linear algebra": {"calculus": true},
	"compilers": {
		"data structures":       true,
		"formal languages":      true,
		"computer organization": true,
	},
	"data structures":       {"discrete math": true},
	"databases":             {"data structures": true},
	"discrete math":         {"intro to programming": true},
	"formal languages":      {"discrete math": true},
	"networks":              {"operating systems": true},
	"operating systems":     {"data structures": true, "computer organization": true},
	"programming languages": {"data structures": true, "computer organization": true},
}

func main() {
	for i, course := range topoSort(prereqs) {
		fmt.Printf("%d:\t%s\n", i+1, course)
	}
}
func topoSort(m map[string]map[string]bool) []string {
	var order []string
	seen := make(map[string]bool)
	satisfied := make(map[string]bool)
	var visitAll func(items map[string]bool) bool

	// returns true if there is a cycle
	visitAll = func(items map[string]bool) bool {
		for item, present := range items {
			if !present { // in case of 'false' entries
				continue
			}

			if !seen[item] {
				seen[item] = true
				cycle := visitAll(m[item])
				if cycle {
					return true
				}
				satisfied[item] = true
				order = append(order, item)
			} else if !satisfied[item] {
				fmt.Printf("Cycle at node %s\n", item)
				return true
			}
		}
		return false
	}
	keys := make(map[string]bool)
	for key := range m {
		keys[key] = true
	}
	cycle := visitAll(keys)
	if cycle {
		return nil
	}
	return order
}
