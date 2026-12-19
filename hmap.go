package main

import (
	"errors"
	"strconv"
	"time"
)

func setKey(key string, value string, opt *string, params *string) (string, error) {
	hmap[key] = value

	if opt != nil {
		intVal, err := strconv.Atoi(*params)
		if err != nil {
			return "", errors.New("couldn't parse string to int")
		}
		ttlmap[key] = intVal
	}

	return "OK", nil
}

func getKey(key string) (string, error) {
	if value, ok := hmap[key]; ok {
		return value, nil
	} else {
		return "(nil)", nil
	}
}

func getTTL(key string) (string, error) {
	if value, ok := ttlmap[key]; ok {
		return strconv.Itoa(value), nil
	} else {
		return "nil", nil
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

