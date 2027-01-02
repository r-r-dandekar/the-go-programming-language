package main

import (
	"crawl/links"
	"flag"
	"fmt"
	"log"
)

type linkList struct { // list of links, not a linked-list
	links []string
	depth int
}

type linkEntry struct {
	link  string
	depth int
}

func main() {
	var maxDepth int
	flag.IntVar(&maxDepth, "depth", 3, "maximum crawl depth")
	flag.Parse()
	worklist := make(chan linkList)     // lists of URLs, may have duplicates
	unseenLinks := make(chan linkEntry) // de-duplicated URLs
	initalLinks := flag.Args()

	// Add command-line arguments to worklist.
	go func() { worklist <- linkList{initalLinks, 0} }()
	// Create 20 crawler goroutines to fetch each unseen link.
	for i := 0; i < 20; i++ {
		go func() {
			for entry := range unseenLinks {

				foundLinks := crawl(entry.link)
				go func(depth int) { worklist <- linkList{foundLinks, depth + 1} }(entry.depth)
			}
		}()
	}
	// The main goroutine de-duplicates worklist items
	// and sends the unseen ones to the crawlers.
	seen := make(map[string]bool)
	for list := range worklist {
		if list.depth < maxDepth {
			for _, link := range list.links {
				if !seen[link] {
					seen[link] = true
					unseenLinks <- linkEntry{link, list.depth}
				}
			}
		}
	}
}

func crawl(url string) []string {
	fmt.Println(url)
	list, err := links.Extract(url)
	if err != nil {
		log.Print(err)
	}
	return list
}
