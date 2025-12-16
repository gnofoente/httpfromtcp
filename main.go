package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		fmt.Printf("\nerr: %v", err)
		return
	}

	for i := range getLinesChannel(file) {
		fmt.Printf("read: %s\n", i)
	}
}

func getLinesChannel(file io.ReadCloser) <-chan string {
	channel := make(chan string)
	line := ""

	go func() {
		for {
			bytes := make([]byte, 8)
			_, err := file.Read(bytes)
			content := string(bytes)
			if err != nil && err.Error() == "EOF" {
				channel <- line + content
				close(channel)
				break
			}

			line += content
			splitLine := strings.Split(line, "\n")
			if len(splitLine) == 2 {
				channel <- splitLine[0]
				line = splitLine[1]
			}
		}
	}()

	return channel
}
