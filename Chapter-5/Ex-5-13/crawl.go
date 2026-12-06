package main

import (
	"crawl/links"
	"fmt"
	"os"
)

var cacheDomains = make(map[string]bool)

func main() {
	args := os.Args[1:]
	for _, url := range args {
		domain, err := links.ExtractDomain(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "crawl: extracting domains: %v\n", err)
		}
		cacheDomains[domain] = true
	}
	breadthFirst(crawl, args)
}

func crawl(url string) []string {
	cache := false
	domain, err := links.ExtractDomain(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "crawl: extracting domains: %v\n", err)
	} else {
		if cacheDomains[domain] {
			cache = true
		}
	}

	fmt.Println(url)
	list, err := links.ExtractAndCache(url, cache)
	if err != nil {
		fmt.Fprintf(os.Stderr, "crawl: %v\n", err)
	}
	return list
}

// breadthFirst calls f for each item in the worklist.
// Any items returned by f are added to the worklist.
// f is called at most once for each item.
func breadthFirst(f func(item string) []string, worklist []string) {
	seen := make(map[string]bool)
	for len(worklist) > 0 {
		items := worklist
		worklist = nil
		for _, item := range items {
			if !seen[item] {
				seen[item] = true
				worklist = append(worklist, f(item)...)
			}
		}
	}
}
