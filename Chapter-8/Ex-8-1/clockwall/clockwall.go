// TCP client to echo a 'wall' of clock servers
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
)

type timeUpdate struct {
	city string
	time string
}

var cityTime map[string]string

func main() {
	updates := make(chan (timeUpdate))
	cityTime = make(map[string]string)
	for _, arg := range os.Args[1:] {
		split := strings.SplitN(arg, "=", 2)
		if len(split) < 2 {
			log.Fatal("Usage: clockwall City=<port>...")
		}
		city := split[0]
		port, err := strconv.Atoi(split[1])
		if err != nil {
			log.Fatalf("clockwall: port '%d' must be a number", port)
		}
		cityTime[city] = "loading"
		go connect(city, port, updates)
	}
	handleUpdates(updates)
}

func connect(city string, port int, updates chan (timeUpdate)) {
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		update := timeUpdate{city, scanner.Text()}
		updates <- update
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

func handleUpdates(updates chan (timeUpdate)) {
	for update := range updates {
		cityTime[update.city] = update.time
		updateTable()
	}
}

func updateTable() {
	const cityWidth, timeWidth = 20, 20
	fmtString := fmt.Sprintf("|%%%ds|%%%ds|\n", cityWidth, timeWidth)
	line := fmt.Sprintf("+%s+%s+\n", strings.Repeat("-", cityWidth), strings.Repeat("-", timeWidth))
	fmt.Print("\033[H\033[2J\033[3J")
	fmt.Print(line)
	fmt.Printf(fmtString, "City", "Time")
	fmt.Print(line)
	for city, time := range cityTime {
		fmt.Printf(fmtString, city, time)
	}
	fmt.Print(line)
}
