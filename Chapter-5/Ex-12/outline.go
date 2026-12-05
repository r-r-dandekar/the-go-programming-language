package main

import (
	"fmt"
	"net/http"
	"os"

	"golang.org/x/net/html"
)

func main() {
	if len(os.Args) > 1 {
		args := os.Args[1:]
		for _, url := range args {

			resp, err := http.Get(url)
			if err != nil {
				fmt.Fprintf(os.Stderr, "outline: GET %v: %v", url, err)
			}
			defer resp.Body.Close()
			doc, err := html.Parse(resp.Body)
			if err != nil {
				fmt.Fprintf(os.Stderr, "outline: parsing HTML: %w", err)
			}
			outline(doc)
		}
	} else {
		fmt.Fprintf(os.Stderr, "outline: no url provided")
	}
}
func outline(doc *html.Node) {
	var depth int
	startElement := func(n *html.Node) {
		if n.Type == html.ElementNode {
			fmt.Printf("%*s<%s>\n", depth*2, "", n.Data)
			depth++
		}
	}
	endElement := func(n *html.Node) {
		if n.Type == html.ElementNode {
			depth--
			fmt.Printf("%*s</%s>\n", depth*2, "", n.Data)
		}
	}
	forEachNode(doc, startElement, endElement)
}

func forEachNode(n *html.Node, pre, post func(n *html.Node)) {
	if pre != nil {
		pre(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		forEachNode(c, pre, post)
	}
	if post != nil {
		post(n)
	}
}
