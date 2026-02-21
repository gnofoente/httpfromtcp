package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nerr: %v", err)
		return
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nerr: %v", err)
		}

		log.Println("connection accepted")

		for i := range getLinesChannel(conn) {
			fmt.Printf("%s\n", i)
		}

		log.Println("channel closed")
	}
}

func getLinesChannel(file io.ReadCloser) <-chan string {
	lines := make(chan string)
	line := ""

	go func() {
		defer file.Close()
		for {
			bytes := make([]byte, 8)
			_, err := file.Read(bytes)
			content := string(bytes)

			if err != nil && err.Error() == "EOF" {
				lines <- line + content
				close(lines)
				break
			}

			line += content
			splitLine := strings.Split(line, "\n")
			if len(splitLine) == 2 {
				lines <- splitLine[0]
				line = splitLine[1]
			}
		}
	}()

	return lines
}
