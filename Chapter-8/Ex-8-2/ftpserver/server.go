// FTPServer creates a custom concurrent FTP server
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const controlPort, dataPort = 8021, 8020
const rootDir = "data"

const salt = "42"

var serverIP = net.IPv4(127, 0, 0, 1)

type client struct {
	c            net.Conn
	dir          string
	name         string
	dataListener net.Listener
}

func main() {
	controlListener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", controlPort))
	if err != nil {
		log.Fatal("ftpserver:", err)
	}

	for {
		conn, err := controlListener.Accept()
		if err != nil {
			log.Print(err) // e.g., connection aborted
			continue
		}
		go handleConn(conn) // handle connections concurrently
	}
}

func handleConn(c net.Conn) {
	defer c.Close()
	sendAndLog(c, "220 service ready\r\n")
	name, err := getName(c)
	if err != nil {
		fmt.Printf("ftpserver: %v\n", err)
		return
	}
	err = checkPassword(c, hash("password")) // For now all passwords are the default, change this!
	if err != nil {
		sendAndLog(c, "530 incorrect password\r\n")
		fmt.Printf("ftpserver: %v\n", err)
		return
	}
	cli := &client{c, "", name, nil}
	log.Print(cli)
	sendAndLog(c, "230 login successful\r\n")

	err = commandLoop(cli)
	for err == nil {
		err = commandLoop(cli)
	}
}

func commandLoop(cli *client) error {
	var verb, arg string
	line, err := readLine(cli.c)
	if err != nil {
		return fmt.Errorf("reading command: %v", err)
	}
	verb, arg, _ = strings.Cut(line, " ")
	verb = strings.ToUpper(verb)

	switch verb {
	case "LS":
		fmt.Printf("ls!!!!! %s\n", arg)
	case "SYST":
		sendAndLog(cli.c, "215 UNIX Type: L8\r\n")
	case "FEAT":
		sendAndLog(cli.c, "502 FEAT not implemented\r\n")
	case "MDTM":
		sendAndLog(cli.c, "502 MDTM not implemented\r\n")
	case "EPSV":
		sendAndLog(cli.c, "502 EPSV not implemented\r\n")
	case "PASV":
		if cli.dataListener != nil {
			cli.dataListener.Close()
		}
		port, err := createDataChannel(cli)
		if err != nil {
			sendAndLog(cli.c, "425 can't open data connection\r\n")
		} else {
			ip4 := serverIP.To4()
			sendAndLog(cli.c, "227 entering passive mode (%d,%d,%d,%d,%d,%d)\r\n",
				ip4[0], ip4[1], ip4[2], ip4[3], port/256, port%256)
		}
	case "LIST":
		list(cli, arg)
	case "CWD":
		cd(cli, arg)
	case "RETR":
		get(cli, arg)
	case "QUIT":
		quit(cli)
	default:
		sendAndLog(cli.c, "Unknown command %s\r\n", verb+" "+arg)
	}

	return nil
}

func quit(cli *client) {
	sendAndLog(cli.c, "221 goodbye!\r\n")
	if cli.dataListener != nil {
		cli.dataListener.Close()
	}
	cli.c.Close()
}

func openDataConnection(cli *client, timeout time.Duration) (net.Conn, error) {
	if cli.dataListener == nil {
		return nil, errors.New("no passive listener")
	}
	defer cli.dataListener.Close()
	if tcpLn, ok := cli.dataListener.(*net.TCPListener); ok && timeout > 0 {
		_ = tcpLn.SetDeadline(time.Now().Add(timeout))
	}
	return cli.dataListener.Accept()
}

func list(cli *client, arg string) {
	// currently only supporting passive mode
	dataConn, err := openDataConnection(cli, 10*time.Second)
	if err != nil {
		sendAndLog(cli.c, "425 can't open data connection\r\n")
		fmt.Fprintf(os.Stderr, "couldn't open data connection: %v\n", err)
		return
	}
	defer dataConn.Close()
	sendAndLog(cli.c, "150 sending directory listing\r\n")
	var dir string
	if arg == "" {
		dir = filepath.Join(rootDir, cli.dir)
	} else {
		dir = filepath.Join(rootDir, cli.dir, arg)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		// handle err
	}

	for _, entry := range entries {
		name := entry.Name()
		sendAndLog(dataConn, "%s\r\n", name)
	}
	sendAndLog(cli.c, "226 directory send OK\r\n")
}

func cd(cli *client, arg string) {
	if arg == "" {
		sendAndLog(cli.c, "550 empty directory name\r\n")
		return
	}
	relDir := filepath.Join(cli.dir, arg)
	absDir := filepath.Join(rootDir, relDir)
	exists, err := dirExists(absDir)
	if err != nil {
		sendAndLog(cli.c, "550 error while changing directory\r\n")
		fmt.Fprintf(os.Stderr, "error while checking directory exists: %v\n", err)
		return
	}
	if !exists {
		sendAndLog(cli.c, "550 directory does not exist\r\n")
		return
	}
	cli.dir = relDir
	sendAndLog(cli.c, "250 changed directory to %s\r\n", relDir)
}

func get(cli *client, arg string) {
	if arg == "" {
		sendAndLog(cli.c, "550 empty directory name\r\n")
		return
	}
	relPath := filepath.Join(cli.dir, arg)
	absPath := filepath.Join(rootDir, relPath)
	exists, err := fileExists(absPath)
	if err != nil {
		sendAndLog(cli.c, "550 error while fetching file\r\n")
		fmt.Fprintf(os.Stderr, "error while checking file exists: %v\n", err)
		return
	}
	if !exists {
		sendAndLog(cli.c, "550 file does not exist\r\n")
		return
	}

	dataConn, err := openDataConnection(cli, 10*time.Second)
	if err != nil {
		sendAndLog(cli.c, "425 can't open data connection\r\n")
		fmt.Fprintf(os.Stderr, "couldn't open data connection: %v\n", err)
		return
	}
	defer dataConn.Close()
	sendAndLog(cli.c, "150 sending file\r\n")

	err = sendFile(dataConn, absPath)
	if err != nil {
		sendAndLog(cli.c, "426 transfer aborted\r\n")
	}

	sendAndLog(cli.c, "226 file successfully fetched\r\n")
}

func sendFile(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(w, f)
	return err
}

func dirExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err // permission denied, I/O error, etc.
}

func fileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return !info.IsDir(), nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err // permission denied, I/O error, etc.
}

func createDataChannel(cli *client) (int, error) {
	var err error
	cli.dataListener, err = net.Listen("tcp", ":0")
	if err != nil {
		return 0, err
	}

	port := cli.dataListener.Addr().(*net.TCPAddr).Port
	log.Print("listener created at port", port)
	return port, nil
}

func sendAndLog(w io.Writer, format string, a ...any) {
	fmt.Fprintf(w, format, a...)
	log.Printf(format, a...)
}

func getName(c net.Conn) (string, error) {
	const maxTries = 5
	var name string

	tries := 0
	for tries < maxTries {
		tries++
		var err error
		var verb string
		line, err := readLine(c)
		if err != nil && err != io.EOF {
			return "", fmt.Errorf("reading client name: %v", err)
		}
		verb, name, _ = strings.Cut(line, " ")
		verb = strings.ToUpper(verb)
		if verb != "USER" {
			return "", fmt.Errorf("bad command, expected 'USER': %v", err)
		}
		name = strings.Trim(name, "\n\r\t ")
		if !validName(name) {
			sendAndLog(c, "530 invalid username \"%s\"\r\n", name)
			continue
		}
		return name, nil
	}
	return "", fmt.Errorf("invalid username")
}

func checkPassword(c net.Conn, expectedHash string) error {
	var password string

	sendAndLog(c, "331 please enter password\n")
	var err error
	var verb string
	line, err := readLine(c)
	if err != nil && err != io.EOF {
		return fmt.Errorf("reading client password: %v", err)
	}
	verb, password, _ = strings.Cut(line, " ")
	password = strings.TrimSpace(password)
	verb = strings.ToUpper(verb)
	if verb != "PASS" {
		return fmt.Errorf("bad command, expected 'PASS': %v", err)
	}
	if hash(password) == expectedHash {
		return nil // success
	}
	return fmt.Errorf("incorrect password")
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(salt + s))
	return hex.EncodeToString(sum[:])
}

func validName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isLower := c >= 'a' && c <= 'z'
		isUpper := c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isUpper && !isDigit && c != '_' {
			return false
		}
	}
	return true
}

func readLine(conn net.Conn) (string, error) {
	if err := conn.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return "", err
	}

	r := bufio.NewReader(conn)
	line, err := r.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), err
}
