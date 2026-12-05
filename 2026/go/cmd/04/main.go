package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/simoncrowe/aoc/2026/go/internal/combos"
)

const letters string = "roygbv"
const illegible byte = '?'

func main() {
	stepPtr := flag.Bool("step", false, "Manually step through each line of input")
	flag.Parse()

	file, err := os.Open("../input/04.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	reader := bufio.NewReader(os.Stdin)
	count := 0
	for _, line := range lines {
		count += len(ShortestPatternBruteForce(line))
		if *stepPtr {
			fmt.Println("\nPress ENTER to process the next line.")
			_, err := reader.ReadString('\n')
			if err != nil {
				log.Fatal(err)
			}
		}
	}
	fmt.Println("Part 1 answer:", count)
	shortest := len(ShortestPattern(strings.Join(lines, "")))
	fmt.Println("Part 2 answer:", shortest)
}

func ShortestPattern(text string) string {
	for l := 1; l <= len(text); l++ {
		pattern, matched := solvePattern(text, l)
		if matched {
			return *pattern
		}
	}
	log.Fatalf("Pattern not found for string %q.", text)
	return ""
}

func solvePattern(text string, length int) (*string, bool) {
	pattern := []byte{}
	var patternStr string
	for i := range length {
		char, found := findChar(i, length, text)
		if !found {
			return &patternStr, false
		}
		pattern = append(pattern, char)
	}
	patternStr = string(pattern)
	return &patternStr, true
}

func findChar(offset, step int, text string) (byte, bool) {
	seen := map[byte]bool{}
	for i := offset; i < len(text); i += step {
		seen[text[i]] = true
	}
	chars := slices.Collect(maps.Keys(seen))
	if seen[illegible] {
		if len(chars) == 1 {
			return byte('r'), true
		}
		if len(chars) == 2 {
			for _, c := range chars {
				if c != illegible {
					return c, true
				}
			}
		}
	} else if len(seen) == 1 {
		return chars[0], true
	}
	return byte(0), false
}

func ShortestPatternBruteForce(text string) string {
	log.Printf("Solving for text %q", text)
	for l := 1; l <= len(text); l++ {
		pattern, matched := solvePatternCombo(text, l)
		if matched {
			return *pattern
		}
	}
	log.Fatalf("Pattern not found for string %q.", text)
	return ""
}

func solvePatternCombo(text string, length int) (*string, bool) {
	sub := text[:length]
	log.Printf("Trying substring %q of length %d.", sub, length)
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
		if text[i] == illegible || text[i] == repeated[i] {
			score++
		}
	}
	return score
}

func getIllegibleIndices(text string) []int {
	indices := []int{}
	for i, char := range text {
		if byte(char) == illegible {
			indices = append(indices, i)
		}
	}
	return indices
}
