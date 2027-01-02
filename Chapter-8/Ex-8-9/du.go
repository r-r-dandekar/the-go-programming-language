// The du command computes the disk usage of the files in a directory.
package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type sizeUpdate struct {
	fileSize int64
	root     string
}
type dirInfo struct {
	nfiles int64
	nbytes int64
}

var verbose = flag.Bool("v", false, "show verbose progress messages")

func main() {
	// Determine the initial directories.
	flag.Parse()
	roots := flag.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	// Traverse each root of the file tree in parallel.
	sizeChannel := make(chan sizeUpdate)
	var n sync.WaitGroup
	for _, root := range roots {
		n.Add(1)
		go walkDir(root, &n, sizeChannel, root)
	}
	go func() {
		n.Wait()
		close(sizeChannel)
	}()
	// Print the results periodically.
	var tick <-chan time.Time
	if *verbose {
		tick = time.Tick(500 * time.Millisecond)
	}
	rootMap := make(map[string]dirInfo)
loop:
	for {
		select {
		case sizeUpdate, ok := <-sizeChannel:
			if !ok {
				break loop // fileSizes was closed
			}
			root := sizeUpdate.root
			entry := rootMap[root]
			entry.nfiles += 1
			entry.nbytes += sizeUpdate.fileSize
			rootMap[root] = entry
		case <-tick:
			printDiskUsage(rootMap)
		}
	}
	printDiskUsage(rootMap) // final totals
}
func printDiskUsage(rootMap map[string]dirInfo) {
	for rootName, entry := range rootMap {
		fmt.Printf("%s : %d files %.1f GB\n", rootName, entry.nfiles, float64(entry.nbytes)/1e9)
	}
}

// walkDir recursively walks the file tree rooted at dir
// and sends the size of each found file on fileSizes.
func walkDir(dir string, n *sync.WaitGroup, fileSizes chan<- sizeUpdate, root string) {
	defer n.Done()
	for _, entry := range dirents(dir) {
		if entry.IsDir() {
			n.Add(1)
			subdir := filepath.Join(dir, entry.Name())
			go walkDir(subdir, n, fileSizes, root)
		} else {
			fileSizes <- sizeUpdate{entry.Size(), root}
		}
	}
}

// sema is a counting semaphore for limiting concurrency in dirents.
var sema = make(chan struct{}, 20)

// dirents returns the entries of directory dir.
func dirents(dir string) []os.FileInfo {
	sema <- struct{}{}        // acquire token
	defer func() { <-sema }() // release token
	entries, err := ioutil.ReadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "du1: %v\n", err)
		return nil
	}
	return entries
}
