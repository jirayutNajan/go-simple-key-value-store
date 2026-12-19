package main

import (
	"errors"
	"slices"
	"strings"
)

func parser(input string) (string, error) {
	var cmd, key, value string
	allowCmds := []string{"GET", "SET", "TTL"}
	opt := []string{}

	splitInput := strings.Split(input, " ")
	inputLength := len(splitInput)
	if inputLength == 0 {
		return "", errors.New("error parsing input")
	}
	if inputLength < 2 || inputLength > 5 || inputLength == 4 || !slices.Contains(allowCmds, splitInput[0]) {
		return "", errors.New("wrong input format: CMD [key] [value] [opt] [value]")
	}

	cmd = splitInput[0]
	key = splitInput[1]
	_, _ = key, value

	switch cmd {
	case "TTL":
		if inputLength > 2 {
			return "", errors.New("wrong input format: TTL [key]")
		}
		// func
		res, err := getTTL(key)
		if err != nil {
			return "", err
		}
		return res, nil
	case "GET":
		if inputLength > 2 {
			return "", errors.New("wrong input format: GET [key]")
		}
		res, err := getKey(key)
		if err != nil {
			return "", err
		}
		return res, nil
	default:
		if cmd != "SET" || len(splitInput) == 2 {
			return "", errors.New("wrong input format")
		}
		value = splitInput[2]
		if inputLength > 3 {
			opt = append(opt, splitInput[3:]...)
			res, err := setKey(key, value, &opt[0], &opt[1])
			if err != nil {
				return "", err
			}
			return res, nil
		} else {
			res, err := setKey(key, value, nil, nil)
			if err != nil {
				return "", nil
			}
			return res, nil
		}
	}
}
