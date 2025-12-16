package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		fmt.Printf("\nerr: %v", err)
		return
	}

	read8Bytes(file)
}

func read8Bytes(file *os.File) {
	offset := 0
	line := ""

	for {
		bytes := make([]byte, 8)
		readBytes, err := file.ReadAt(bytes, int64(offset))
		content := string(bytes)

		if err != nil && err.Error() == "EOF" {
			fmt.Printf("read: %s\n", line+content)
			break
		}

		offset += readBytes

		line += content
		splitLine := strings.Split(line, "\n")
		if len(splitLine) == 2 {
			fmt.Printf("read: %s\n", splitLine[0])
			line = splitLine[1]
		}
	}
}
