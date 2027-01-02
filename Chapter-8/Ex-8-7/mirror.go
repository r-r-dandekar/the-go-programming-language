package main

import (
	"fmt"
	"mirror/links"
	"os"
)

const nGoRoutines = 10

var cacheDomains = make(map[string]bool)

func main() {
	args := os.Args[1:]

	for _, url := range args {
		domain, err := links.ExtractDomain(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mirror: extracting domains: %v\n", err)
		}
		cacheDomains[domain] = true
	}

	worklist := make(chan []string)
	unseenLinks := make(chan string)

	go func() { worklist <- os.Args[1:] }()

	for i := 0; i < nGoRoutines; i++ {
		go func() {
			for link := range unseenLinks {
				foundLinks := crawl(link)
				go func() { worklist <- foundLinks }()
			}
		}()
	}

	seen := make(map[string]bool)
	for links := range worklist {
		for _, link := range links {
			if !seen[link] {
				seen[link] = true
				unseenLinks <- link
			}
		}
	}
}

func crawl(url string) []string {
	cache := false
	domain, err := links.ExtractDomain(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mirror: extracting domains: %v\n", err)
	} else {
		if cacheDomains[domain] {
			cache = true
		}
	}

	fmt.Println(url)
	list, err := links.ExtractAndCache(url, cache)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mirror: %v\n", err)
	}
	return list
}
