// Xmlselect prints the text of selected elements of an XML document.
package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	dec := xml.NewDecoder(os.Stdin)
	var stack []xml.StartElement // stack of element names
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "xmlselect: %v\n", err)
			os.Exit(1)
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			stack = append(stack, tok) // push
		case xml.EndElement:
			stack = stack[:len(stack)-1] // pop
		case xml.CharData:
			if containsAll(stack, os.Args[1:]) {
				s := joinElems(stack)
				fmt.Printf("%s: %s\n", s, tok)
			}
		}
	}
}

// joinElems combines element names from a slice into a single string
// for brevity, it doesn't include the attributes
func joinElems(x []xml.StartElement) string {
	s := ""
	for _, e := range x {
		s += e.Name.Local + " "
	}
	return s[:len(s)-1]
}

// containsAll reports whether x contains the elements of y, in order.
func containsAll(x []xml.StartElement, y []string) bool {
	for len(y) <= len(x) {
		if len(y) == 0 {
			return true
		}
		if match(x[0], y[0]) {
			y = y[1:]
		}
		x = x[1:]
	}
	return false
}

func match(x xml.StartElement, y string) bool {
	if strings.Contains(y, "=") {
		attr, val, ok := strings.Cut(y, "=")
		if !ok {
			return false
		}
		for _, a := range x.Attr {
			if a.Name.Local == attr && a.Value == val {
				return true
			}
		}
		return false
	} else {
		return x.Name.Local == y
	}
}
