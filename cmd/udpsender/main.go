package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

const localhost = "localhost:42069"

func main() {
	address, err := net.ResolveUDPAddr("udp", localhost)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving UDP address: %v", err)
	}

	connection, err := net.DialUDP("udp", nil, address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error dialing UDP: %v", err)
	}
	defer connection.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")

		data, _, err := reader.ReadLine()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading line: %v", err)
		}

		if string(data) == "$END" {
			break
		}

		_, err = connection.Write(data)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error writing: %v", err)
		} else {
			fmt.Println("written.")
		}
	}
}
