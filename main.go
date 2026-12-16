package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

var hmap =  make(map[string]string)

func main() {
	var input string
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// SET [key] [value] EX [value]
		// GET [key]
		// TTL [key]

		var cmd, key, value string
		opt := []string{}

		if !scanner.Scan() {
			log.Fatalln("Couldn't parse input")
		}
		input = scanner.Text()

		splitInput := strings.Split(input, " ")
		inputLength := len(splitInput)
		if inputLength == 0 {
			continue
		}
		if inputLength < 2 || inputLength > 5 || inputLength == 4  {
			fmt.Println("Wrong input format")
			continue
		}

		cmd = splitInput[0]
		key = splitInput[1]
		_, _ = key, value

		if cmd == "TTL" {
			if inputLength > 2 {
				fmt.Println("Wrong input format: TTL [key]")
			}
			// func
		} else if cmd == "GET" {
			if inputLength > 2 {
				fmt.Println("Wrong input format: GET [key]")
			}
			// func
		} else {
			if inputLength == 3 {
				value = splitInput[2]
				opt = append(opt, splitInput[2:]...)
			}
			// func
		}
	}
}
