// findelement finds the first HTML element with specified id attribute
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"golang.org/x/net/html"
)

func main() {
	var reader io.Reader
	if len(os.Args) > 2 {
		url := os.Args[1]
		key := os.Args[2]

		doc, err := htmlFromURL(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "findelement: %v: %v", url, err)
			return
		}

		s, err := prettyPrintHTML(ElementByID(doc, key))
		if err != nil {
			fmt.Fprintf(os.Stderr, "findelement: pretty-printing %v: %v", url, err)
		}
		fmt.Printf("%s", s)
	} else if len(os.Args) > 1 {
		key := os.Args[1]
		reader = os.Stdin
		doc, err := htmlFromReader(reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "findelement: stdin: %v", err)
			return
		}
		s, err := prettyPrintHTML(ElementByID(doc, key))
		if err != nil {
			fmt.Fprintf(os.Stderr, "findelement: pretty-printing: %v", err)
		}
		fmt.Printf("%s", s)
	} else {
		fmt.Fprintf(os.Stderr, "findelement: need at least 1 argument")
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

func ElementByID(doc *html.Node, id string) *html.Node {
	var result *html.Node = nil
	check := func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return false
		}
		for _, a := range n.Attr {
			if a.Key == "id" && a.Val == id {
				result = n
				return true
			}
		}
		return false
	}

	forEachNode(doc, check, nil)

	return result
}

func forEachNode(n *html.Node, pre, post func(n *html.Node) bool) bool {
	if pre != nil {
		found := pre(n)
		if found {
			return true
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		found := forEachNode(c, pre, post)
		if found {
			return true
		}
	}
	if post != nil {
		found := post(n)
		if found {
			return true
		}
	}
	return false
}
