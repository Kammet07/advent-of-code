package main

import (
	"bufio"
	"log"
	"os"
)

func readFile(route string) ([]string, error) {
	log.Printf("readFile(%v)", route)
	file, err := os.Open(route)
	var result []string

	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
