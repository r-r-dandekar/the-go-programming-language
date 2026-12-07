// findelement finds the first HTML element with specified id attribute
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"

	"golang.org/x/net/html"
)

func main() {
	var reader io.Reader
	if len(os.Args) > 1 {
		url := os.Args[1]

		doc, err := htmlFromURL(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "findelement: %v: %v", url, err)
			return
		}

		images := ElementsByTagName(doc, "img")
		headings := ElementsByTagName(doc, "h1", "h2", "h3", "h4")

		fmt.Printf("Images:\n")
		for _, n := range images {
			s, err := prettyPrintHTML(n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "findelement: pretty-printing %v: %v", url, err)
			}
			fmt.Printf("%s", s)
		}
		fmt.Printf("\n\nHeadings:\n")
		for _, n := range headings {
			s, err := prettyPrintHTML(n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "findelement: pretty-printing %v: %v", url, err)
			}
			fmt.Printf("%s", s)
		}
	} else {
		reader = os.Stdin
		doc, err := htmlFromReader(reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "findelement: stdin: %v", err)
			return
		}

		images := ElementsByTagName(doc, "img")
		headings := ElementsByTagName(doc, "h1", "h2", "h3", "h4")

		fmt.Printf("Images:\n")
		for _, n := range images {
			s, err := prettyPrintHTML(n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "findelement: pretty-printing: %v", err)
			}
			fmt.Printf("%s", s)
		}
		fmt.Printf("\n\nHeadings:\n")
		for _, n := range headings {
			s, err := prettyPrintHTML(n)
			if err != nil {
				fmt.Fprintf(os.Stderr, "findelement: pretty-printing: %v", err)
			}
			fmt.Printf("%s", s)
		}
	}
}

func htmlFromURL(url string) (*html.Node, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET %v: %v", url, err)
	}
	defer resp.Body.Close()
	return htmlFromReader(resp.Body)
}

func htmlFromReader(reader io.Reader) (*html.Node, error) {
	doc, err := html.Parse(reader)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	return doc, nil
}

func ElementsByTagName(doc *html.Node, name ...string) []*html.Node {
	var result []*html.Node
	check := func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if slices.Contains(name, n.Data) {
			result = append(result, n)
			return
		}
	}

	forEachNode(doc, check, nil)

	return result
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
