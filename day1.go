package main

import (
	"log"
	"regexp"
	"strconv"
)

func partOne() {
	data, err := readFile("./input/day1.txt")
	if err != nil {
		log.Fatal(err)
	}

	re := regexp.MustCompile("[0-9]")

	result := 0

	for _, v := range data {
		numbers := re.FindAllString(v, -1)
		i, err := strconv.Atoi(numbers[0] + numbers[len(numbers)-1])
		if err != nil {
			log.Fatal(err)
		}

		result += i
	}

	log.Printf("Day 1 Part 1 result is %d", result)
}

func partTwo() {
	data, err := readFile("./input/day1.txt")
	if err != nil {
		log.Fatal(err)
	}

}
