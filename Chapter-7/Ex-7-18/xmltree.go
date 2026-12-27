// Xmltree constructs a tree of nodes to represent an XML document
package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

type Node interface{} // CharData or *Element

type CharData string

type Element struct {
	Type     xml.Name
	Attr     []xml.Attr
	Children []Node
}

func xmlTree(r io.Reader) *Element {
	dec := xml.NewDecoder(r)
	root := &Element{}
	stack := []*Element{}
	stack = append(stack, root)
	curr := root
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		} else if err != nil {
			panic(fmt.Errorf("xmltree: %v\n", err))
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			e := makeElement(tok)
			curr.Children = append(curr.Children, e) // add to children
			stack = append(stack, e)                 // push
			curr = e
		case xml.EndElement:
			stack = stack[:len(stack)-1] // pop
			curr = stack[len(stack)-1]
		case xml.CharData:
			text := strings.TrimSpace(string(tok))
			if text != "" {
				curr.Children = append(curr.Children, CharData(text))
			}
		}
	}
	return root
}

func makeElement(x xml.StartElement) *Element {
	e := Element{x.Name, x.Attr, []Node{}}
	return &e
}

func prettyPrint(tree Node, level int) {
	switch tree := (tree).(type) {
	case CharData:
		fmt.Printf("%s %s\n", strings.Repeat("\t", level), tree)
	case *Element:
		fmt.Printf("%s <%s>\n", strings.Repeat("\t", level), tree.Type.Local)
		for _, child := range tree.Children {
			prettyPrint(child, level+1)
		}
		fmt.Printf("%s </%s>\n", strings.Repeat("\t", level), tree.Type.Local)
	}
}

func main() {
	tree := xmlTree(os.Stdin)
	prettyPrint(tree, 0)
}
