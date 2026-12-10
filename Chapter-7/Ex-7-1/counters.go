// counters implements word counters and line counters that satisfy the Writer interface
package main

import (
	"bufio"
	"bytes"
	"fmt"
)

type WordCounter int

func (c *WordCounter) Write(p []byte) (int, error) {
	scanner := bufio.NewScanner(bytes.NewReader(p))
	scanner.Split(bufio.ScanWords)
	numWords := 0
	for scanner.Scan() {
		numWords++
	}
	if err := scanner.Err(); err != nil {
		return int(numWords), err
	}
	*c += WordCounter(numWords)
	return numWords, nil
}

type LineCounter int

func (c *LineCounter) Write(p []byte) (int, error) {
	scanner := bufio.NewScanner(bytes.NewReader(p))
	scanner.Split(bufio.ScanLines)
	numWords := 0
	for scanner.Scan() {
		numWords++
	}
	if err := scanner.Err(); err != nil {
		return int(numWords), err
	}
	*c += LineCounter(numWords)
	return numWords, nil
}

func main() {
	var c LineCounter
	c.Write([]byte("hello"))
	fmt.Println(c) // "5", = len("hello")
	c = 0          // reset the counter
	var name = "Dolly"
	fmt.Fprintf(&c, "hello, %s", name)
	fmt.Println(c) // "12", = len("hello, Dolly")
}
