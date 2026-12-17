package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

var hmap =  make(map[string]string)
var ttlmap = make(map[string]int) // "key": "ttl" (seconds)

func setKey(key string, value string, opt *string, params *string) {
	hmap[key] = value

	if opt != nil {
		intVal, err := strconv.Atoi(*params)
		if err != nil {
			fmt.Println("Couldn't parse string to int")
			return
		}
		ttlmap[key] = intVal
	}

	fmt.Println("OK")
}

func getKey(key string) {
	if value, ok := hmap[key]; ok {
		fmt.Println(value)
	} else {
		fmt.Println("(nil)")
	}
}

func getTTL(key string) {
	if value, ok := ttlmap[key]; ok {
		fmt.Println(value)
	} else {
		fmt.Println("(nil)")
	}
}

func checkTTL() {
	for ; ; time.Sleep(time.Second) {
		for key, ttl := range ttlmap {
			ttl--;
			ttlmap[key] = ttl
			if ttl <= 0 {
				delete(ttlmap, key)
				delete(hmap, key)
			}
		}
	}
}

func main() {
	go checkTTL()

	var input string
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// SET [key] [value] EX [value]
		// GET [key]
		// TTL [key]

		var cmd, key, value string
		allowCmds := []string{"GET", "SET", "TTL"}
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
		if inputLength < 2 || inputLength > 5 || inputLength == 4 || !slices.Contains(allowCmds, splitInput[0]) {
			fmt.Println("Wrong input format: CMD [key] [value] [opt] [value]")
			continue
		}

		cmd = splitInput[0]
		key = splitInput[1]
		_, _ = key, value

		switch cmd {
			case "TTL":
				if inputLength > 2 {
					fmt.Println("Wrong input format: TTL [key]")
				}
				// func
				getTTL(key)
			case "GET":
				if inputLength > 2 {
					fmt.Println("Wrong input format: GET [key]")
				}
				getKey(key)
			default:
				if cmd != "SET" {
					fmt.Println("Wrong input format")
					continue
				}
				value = splitInput[2]
				if inputLength > 3 {
					opt = append(opt, splitInput[3:]...)
					setKey(key, value, &opt[0], &opt[1])
				} else {
					setKey(key, value, nil, nil)
				}
		}
	}
}
