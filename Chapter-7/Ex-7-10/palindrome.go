package main

import (
	"fmt"
	"sort"
)

type StringSlice []string

func (p StringSlice) Len() int           { return len(p) }
func (p StringSlice) Less(i, j int) bool { return p[i] < p[j] }
func (p StringSlice) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

func IsPalindrome(s sort.Interface) bool {
	n := s.Len()
	for i := range n {
		j := n - 1 - i
		if !(!s.Less(i, j) && !s.Less(j, i)) {
			return false
		}
	}
	return true
}

func main() {
	pali := StringSlice{"hello", "bye", "hi", "bye", "hello"}
	fmt.Printf("%s is palindrome: %v\n", pali, IsPalindrome(pali))
	notPali := StringSlice{"hello", "bye", "hi", "hi", "hello"}
	fmt.Printf("%s is palindrome: %v\n", notPali, IsPalindrome(notPali))
}
