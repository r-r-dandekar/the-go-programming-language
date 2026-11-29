package main

import (
	"fmt"
	"os"

	"golang.org/x/net/html"
)

func main() {
	doc, err := html.Parse(os.Stdin)

	if err != nil {
		fmt.Fprintf(os.Stderr, "docmap: %v\n", err)
		os.Exit(1)
	}
	counts := make(map[string]int)
	docmap(&counts, doc)
	for k, v := range counts {
		fmt.Printf("%v : %v\n", k, v)
	}
}
func docmap(counts *map[string]int, n *html.Node) {
	if n.Type == html.ElementNode {
		(*counts)[n.Data]++
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		docmap(counts, c)
	}
}
