package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

func echo(c net.Conn, shout string, delay time.Duration) {
	fmt.Fprintln(c, "\t", strings.ToUpper(shout))
	time.Sleep(delay)
	fmt.Fprintln(c, "\t", shout)
	time.Sleep(delay)
	fmt.Fprintln(c, "\t", strings.ToLower(shout))
}
func handleConn(c net.Conn) {
	input := bufio.NewScanner(c)

	textChan := make(chan string)
	end := make(chan struct{})

	go func(input *bufio.Scanner) {
		for input.Scan() {
			textChan <- input.Text()
		}
		end <- struct{}{}
	}(input)

	timeout := false
	for !timeout {
		select {
		case <-time.After(10 * time.Second):
			timeout = true
		case text := <-textChan:
			go echo(c, text, 1*time.Second)
		}
	}
	if !timeout {
		<-end // wait for end
	}

	// NOTE: ignoring potential errors from input.Err()
	c.Close()
}

func main() {
	listener, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err) // e.g., connection aborted
			continue
		}
		handleConn(conn) // handle one connection at a time
	}
}
