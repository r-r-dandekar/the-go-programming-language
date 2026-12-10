package main

import (
	"fmt"
	"io"
	"os"
)

type CountWriter struct {
	writer io.Writer
	count  int64
}

func (c *CountWriter) Write(p []byte) (int, error) {
	n, err := c.writer.Write(p)
	c.count += int64(n)
	return n, err
}

func CountingWriter(w io.Writer) (io.Writer, *int64) {
	c := CountWriter{w, 0}
	return &c, &c.count
}

func main() {
	w, pi := CountingWriter(os.Stdout)
	fmt.Fprintf(w, "Hello, %d\n", *pi)
	fmt.Fprintf(w, "once more %d\n", *pi)
}
