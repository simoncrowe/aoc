package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("../input/08-test.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	seed, start, length := parseInput(scanner)
	password := generatePassword(seed, start, length)
	fmt.Printf("Part 1: %q", password)
	//fmt.Printf("Part 2: %q", password2)
}

func parseInput(lines *bufio.Scanner) (string, int, int) {
	lines.Scan()
	seedLn := lines.Text()
	seed := regexp.MustCompile(`Seed: ([a-z]+)`).FindStringSubmatch(seedLn)[1]
	lines.Scan()
	startLn := lines.Text()
	rawStart := regexp.MustCompile(`Password start: ([0-9]+)`).FindStringSubmatch(startLn)[1]
	start := parseInt(rawStart)
	lines.Scan()
	lengthLn := lines.Text()
	rawLength := regexp.MustCompile(`Password length: ([0-9]+)`).FindStringSubmatch(lengthLn)[1]
	length := parseInt(rawLength)
	return seed, start, length
}

func generatePassword(seed string, start, length int) string {
	working := strings.Split(seed, "")
	n := 1
	for len(working) < start+length {
		chunk := slices.Clone(working[n-1 : (n*2)-1])
		slices.Reverse(chunk)
		for _, char := range chunk {
			working = append(working, char)
		}
		n++
	}
	password := working[start-1 : start+length-1]
	return strings.Join(password, "")
}

func parseInt(input string) int {
	result, err := strconv.Atoi(input)
	if err != nil {
		log.Fatal(err)
	}
	return result
}
