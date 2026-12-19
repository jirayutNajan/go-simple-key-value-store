package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

var hmap =  make(map[string]string)
var ttlmap = make(map[string]int) // "key": "ttl" (seconds)

func main() {
	go checkTTL()

	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatalln("Listening error", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Error reading string", err)
			return
		}
		trimMessage := strings.TrimSpace(message)

		res, err := parser(trimMessage)
		if err != nil {
			_, err := fmt.Fprintf(conn, "Error: %v\n", err)
			if err != nil {
				log.Println("Error writing", err)
			}
			continue
		}

		_, err = fmt.Fprintf(conn, "%s\n", res)
		if err != nil {
			log.Println("Writing Error", err)
		}
	}
}
