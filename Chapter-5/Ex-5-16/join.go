package main

import "fmt"

func main() {
	fmt.Println(join("-", "hello", "there"))
}

func join(sep string, elems ...string) string {
	joined := ""
	currentSep := ""
	for _, str := range elems {
		joined = joined + currentSep + str
		currentSep = sep
	}
	return joined
}
