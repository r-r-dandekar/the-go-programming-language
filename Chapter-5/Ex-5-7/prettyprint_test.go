package main

import (
	"testing"
)

func TestPalindrome(t *testing.T) {
	urls := []string{"https://gppune.ac.in", "https://google.com", "https://xkcd.com"}
	for _, url := range urls {
		_, err := prettyPrintURL(url)
		if err != nil {
			t.Error("%w", err)
		}
	}
}
