package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("../input/08.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	seed, start, length := parseInput(scanner)
	password := generateSubstr(seed, start, length)
	fmt.Printf("Part 1: %q", password)
	newStart := start + 100_000_000_000_000
	password2 := []string{}
	for i := newStart; i < newStart+length; i++ {
		password2 = append(password2, computeLetter(seed, i))
	}
	fmt.Printf("Part 2: %q", strings.Join(password2, ""))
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

func generateSubstr(seed string, start, length int) string {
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

func computeLetter(seed string, n int) string {
	n-- // correct for 1-based
	log.Printf("Starting idx: %d", n)
	for n >= len(seed) {
		k := n - len(seed)
		row := triRoot(k)
		col := k - row*(row+1)/2
		n = 2*row - col
		log.Printf("new idx: %d", n)
	}
	return seed[n : n+1]
}

func triRoot(n int) int {
	square := (float64(n) * 8.0) + 1.0
	double := -1.0 + math.Sqrt(square)
	return int(double / 2)
}

func tri(n int) int {
	return (n * (n + 1)) / 2
}

func parseInt(input string) int {
	result, err := strconv.Atoi(input)
	if err != nil {
		log.Fatal(err)
	}
	return result
}
