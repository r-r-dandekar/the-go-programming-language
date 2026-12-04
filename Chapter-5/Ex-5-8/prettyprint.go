// prettyprint: pretty-prints an HTML doc
package main

import (
	"fmt"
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

func prettyPrintHTML(doc *html.Node) (string, error) {
	if doc == nil {
		return "", nil
	}
	var sb strings.Builder
	forEachNodeSB(doc, startElement, endElement, &sb)
	return sb.String(), nil
}

func forEachNodeSB(n *html.Node, pre, post func(n *html.Node, sb *strings.Builder), sb *strings.Builder) {
	if pre != nil {
		pre(n, sb)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		forEachNodeSB(c, pre, post, sb)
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
