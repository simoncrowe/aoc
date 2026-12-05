package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/simoncrowe/aoc/2026/go/internal/combos"
)

const letters string = "roygbv"
const illegible string = "?"

func main() {
	file, err := os.Open("../input/04.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	count := 0
	for _, line := range lines {
		count += len(ShortestPattern(line))
	}
	fmt.Println("Part 1 answer:", count)
	fmt.Println("Part 2 answer:")
}

func ShortestPattern(text string) string {
	for l := 1; l <= len(text); l++ {
		pattern, matched := solvePattern(text, l)
		if matched {
			return *pattern
		}
	}
	log.Fatalf("Pattern not found for string %q", text)
	return ""
}

func solvePattern(text string, length int) (*string, bool) {
	sub := text[:length]
	var score int
	illegibleIndices := getIllegibleIndices(sub)
	if len(illegibleIndices) > 0 {
		choices := strings.Split(letters, "")
		for combo := range combos.Product(choices, len(illegibleIndices)) {
			permutation := make([]string, length)
			for i := range length {
				permutation[i] = string(sub[i])
			}
			for i, choice := range combo {
				permutation[illegibleIndices[i]] = choice
			}
			pattern := strings.Join(permutation, "")
			score := scorePattern(pattern, text)
			if score == len(text) {
				return &pattern, true
			}
		}
	} else {
		score = scorePattern(sub, text)
		if score == len(text) {
			return &sub, true
		}
	}

	return nil, false
}

func scorePattern(pattern, text string) int {
	repeated := strings.Repeat(pattern, (len(text)/len(pattern))+1)
	score := 0
	for i := 0; i < len(text); i++ {
		if text[i] == illegible[0] || text[i] == repeated[i] {
			score++
		}
	}
	return score
}

func getIllegibleIndices(text string) []int {
	indices := []int{}
	for i, char := range text {
		if byte(char) == illegible[0] {
			indices = append(indices, i)
		}
	}
	return indices
}
