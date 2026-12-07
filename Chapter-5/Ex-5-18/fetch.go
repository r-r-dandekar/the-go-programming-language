// fetch downloads a URL and stores it in a local file
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage:\n    fetch <url>...")
		return
	}
	for _, arg := range os.Args[1:] {
		filename, n, err := fetch(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fetch: %v\n", err)
			return
		}
		fmt.Printf("Saved file %s (%d bytes)\n", filename, n)
	}
}

// Fetch downloads the URL and returns the
// name and length of the local file.
func fetch(url string) (filename string, n int64, err error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	local := path.Base(resp.Request.URL.Path)
	if local == "/" {
		local = "index.html"
	}
	f, err := os.Create(local)
	defer func() {
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
	}()
	if err != nil {
		return "", 0, err
	}
	n, err = io.Copy(f, resp.Body)
	return local, n, err
}
