package main

import (
	"fmt"
	"strings"
)

func main() {
	s := expand("Hello, $this is a $test!", func(s string) string {
		return "\"" + s + "\""
	})
	fmt.Printf("%s\n", s)
}

func expand(s string, f func(string) string) string {
	dollarSplit := strings.Split(s, "$")
	expanded := dollarSplit[0]
	for i := 1; i < len(dollarSplit); i++ {
		before, after, found := strings.Cut(dollarSplit[i], " ")
		expanded += f(before)
		if found {
			expanded += " " + after
		}
	}
	return expanded
}
