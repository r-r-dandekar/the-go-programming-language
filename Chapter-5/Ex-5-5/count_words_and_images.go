// count the number of words and images in an HTML document, given a URL
package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strings"

	"golang.org/x/net/html"
)

func main() {
	for true {
		var str string
		_, err := fmt.Scan(&str)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			continue
		}
		words, images, err := CountWordsAndImages(str)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			continue
		}
		fmt.Printf("words: %v\nimages: %v\n", words, images)
	}
}

// CountWordsAndImages does an HTTP GET request for the HTML
// document url and returns the number of words and images in it.
func CountWordsAndImages(url string) (words, images int, err error) {
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	doc, err := html.Parse(resp.Body)
	resp.Body.Close()
	if err != nil {
		err = fmt.Errorf("parsing HTML: %s", err)
		return
	}
	words, images = countWordsAndImages(doc)
	return
}
func countWordsAndImages(n *html.Node) (words, images int) {
	words, images = 0, 0
	if n.Type == html.ElementNode {
		if ignore(n.Data) {
			return
		}
		if n.Data == "img" {
			images = 1
		}
	} else if n.Type == html.TextNode {
		var err error
		words, err = countWords(n.Data)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w, i := countWordsAndImages(c)
		words += w
		images += i
	}
	return
}

func ignore(s string) bool {
	return s == "script" || s == "style"
}

func countWords(str string) (int, error) {
	scanner := bufio.NewScanner(strings.NewReader(str))
	scanner.Split(bufio.ScanWords)

	wordcount := 0

	for scanner.Scan() {
		scanner.Text()
		wordcount++
	}

	if err := scanner.Err(); err != nil {
		fmt.Errorf("error counting words: %w", err)
		return 0, err
	}

	return wordcount, nil
}
