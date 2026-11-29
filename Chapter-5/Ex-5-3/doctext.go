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
	doctext(doc)
}
func doctext(n *html.Node) {
	if n.Type == html.ElementNode {
		if ignore(n.Data) {
			return
		}
		if newline(n.Data) {
			fmt.Printf("\n")
		}
	}
	if n.Type == html.TextNode {
		fmt.Printf("%v ", n.Data)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		doctext(c)
	}
}
func ignore(s string) bool {
	return s == "script" || s == "style"
}
func newline(s string) bool {
	return s == "br" || s == "h1" || s == "h2" || s == "h3" || s == "h4" || s == "h5" || s == "h6"
}
