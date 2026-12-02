// prettyprint: pretty-prints an HTML doc
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"
)

var depth int

// a void element which can't have a child node or descendant content
var voidElement = map[string]bool{
	"area": true, "base": true, "br": true, "col": true,
	"embed": true, "hr": true, "img": true, "input": true,
	"link": true, "meta": true, "source": true, "track": true,
	"wbr": true,
}

func main() {
	var reader io.Reader
	if len(os.Args) > 1 {
		args := os.Args[1:]
		for _, url := range args {

			str, err := prettyPrintURL(url)
			if err != nil {
				fmt.Fprintf(os.Stderr, "prettyprint: %v: %v", url, err)
				return
			}

			fmt.Print(str)
		}
	} else {
		reader = os.Stdin
		str, err := prettyPrintReader(reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "prettyprint: stdin: %v", err)
			return
		}

		fmt.Print(str)
	}
}

func prettyPrintURL(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("GET %v: %v", url, err)
	}
	defer resp.Body.Close()
	return prettyPrintReader(resp.Body)
}

func prettyPrintReader(reader io.Reader) (string, error) {
	var sb strings.Builder
	doc, err := html.Parse(reader)
	if err != nil {
		return "", fmt.Errorf("parsing HTML: %w", err)
	}
	forEachNode(doc, startElement, endElement, &sb)
	return sb.String(), nil
}

func forEachNode(n *html.Node, pre, post func(n *html.Node, sb *strings.Builder), sb *strings.Builder) {
	if pre != nil {
		pre(n, sb)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		forEachNode(c, pre, post, sb)
	}
	if post != nil {
		post(n, sb)
	}
}

func startElement(n *html.Node, sb *strings.Builder) {
	if n.Type == html.ElementNode {
		fmt.Fprintf(sb, "%*s<%s", depth*2, "", n.Data)
		for _, a := range n.Attr {
			fmt.Fprintf(sb, " %s=%s", a.Key, a.Val)
		}
		if voidElement[n.Data] {
			fmt.Fprintf(sb, "/>\n")
		} else {
			fmt.Fprintf(sb, ">\n")
		}
		depth++
	}
	if n.Type == html.TextNode {
		fmt.Fprintf(sb, "%*s%s\n", depth*2, "", strings.Trim(n.Data, " \n\t"))
	}
	if n.Type == html.CommentNode {
		fmt.Fprintf(sb, "%*s<!-- %s -->\n", depth*2, "", n.Data)
	}
}
func endElement(n *html.Node, sb *strings.Builder) {
	if n.Type == html.ElementNode {
		depth--
		if !voidElement[n.Data] {
			fmt.Fprintf(sb, "%*s</%s>\n", depth*2, "", n.Data)
		}
	}
}
