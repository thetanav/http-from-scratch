package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	// Resolve UDP address
	udpAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Fatal("Failed to resolve UDP address:", err)
	}

	// Dial UDP connection
	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		log.Fatal("Failed to dial UDP:", err)
	}
	defer conn.Close()

	// Create a reader from stdin
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("UDP sender ready. Type your messages:")

	for {
		fmt.Print("> ") // Prompt
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Failed to read input:", err)
			continue
		}

		line = strings.TrimSpace(line) // Remove newline
		if line == "" {
			continue
		}

		_, err = conn.Write([]byte(line))
		if err != nil {
			log.Println("Failed to send UDP message:", err)
			continue
		}
	}
}

