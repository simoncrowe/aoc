package main

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/simoncrowe/aoc/2026/go/internal/combos"
	"log"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("../input/05.txt")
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

	ops := ParseOps(lines[0])

	sumOne := 0
	for _, result := range GetUniqueResults(ops, 3) {
		sumOne += result
	}
	fmt.Println("Part 1 answer:", sumOne)

	sumTwo := 0
	for _, result := range GetAllUniqueResults(ops, 4) {
		sumTwo += result
	}
	fmt.Println("Part 2 answer:", sumTwo)
}

func ParseOps(input string) []func(string) string {
	ops := []func(string) string{}
	rawOps := strings.Split(input, " ")
	for _, rawOp := range rawOps {
		op, err := ParseOp(rawOp)
		if err != nil {
			log.Fatal(err)
		}
		ops = append(ops, op)
	}
	return ops
}

func ParseOp(raw string) (func(string) string, error) {
	insertMatch := regexp.MustCompile(`\[([0-9]+)\]`).FindStringSubmatch(raw)
	if len(insertMatch) == 2 {
		rawVal := insertMatch[1]
		insert := func(input string) string {
			if input == "0" {
				return rawVal
			} else {
				return input + rawVal
			}
		}
		return insert, nil
	}

	mulMatch := regexp.MustCompile(`\[\*([0-9]+)\]`).FindStringSubmatch(raw)
	if len(mulMatch) == 2 {
		rawVal := mulMatch[1]
		val := parseInt(rawVal)
		mul := func(input string) string {
			inputVal := parseInt(input)
			return strconv.Itoa(val * inputVal)
		}
		return mul, nil
	}

	divMatch := regexp.MustCompile(`\[/([0-9]+)\]`).FindStringSubmatch(raw)
	if len(divMatch) == 2 {
		rawVal := divMatch[1]
		val := parseInt(rawVal)
		div := func(input string) string {
			inputVal := parseInt(input)
			return strconv.Itoa(inputVal / val)
		}
		return div, nil
	}

	replaceMatch := regexp.MustCompile(`\[([0-9])->([0-9])\]`).FindStringSubmatch(raw)
	if len(replaceMatch) == 3 {
		valA := replaceMatch[1]
		valB := replaceMatch[2]
		replace := func(input string) string {
			return strings.ReplaceAll(input, valA, valB)
		}
		return replace, nil
	}

	if regexp.MustCompile(`\[oct\]`).FindString(raw) == "[oct]" {
		oct := func(input string) string {
			return fmt.Sprintf("%o", parseInt(input))
		}
		return oct, nil
	}

	if regexp.MustCompile(`\[bksp\]`).FindString(raw) == "[bksp]" {
		oct := func(input string) string {
			if len(input) == 1 {
				return "0"
			}
			return input[:len(input)-1]
		}
		return oct, nil
	}

	return func(s string) string { return s }, errors.New("No matching operation found")
}

func GetUniqueResults(ops []func(string) string, n int) []int {
	resultsSeen := map[string]bool{}
	for i := range n + 1 {
		for ops := range combos.Product(ops, i) {
			value := "0"
			for _, op := range ops {
				value = op(value)
			}
			resultsSeen[value] = true
		}
	}
	results := []int{}
	for rawResult := range maps.Keys(resultsSeen) {
		results = append(results, parseInt(rawResult))
	}
	return results
}

func parseInt(input string) int {
	result, err := strconv.Atoi(input)
	if err != nil {
		log.Fatal(err)
	}
	return result
}

func GetAllUniqueResults(ops []func(string) string, maxLen int) []int {
	nodeCount := int(math.Pow10(maxLen))
	edges := make([][]int, nodeCount)
	log.Printf("Building graph for numbers 0...%d", nodeCount-1)
	for i := range nodeCount {
		for j := range nodeCount {
			in := strconv.Itoa(i)
			out := strconv.Itoa(j)
			for _, op := range ops {
				if op(in) == out {
					edges[i] = append(edges[i], j)
					break
				}
			}
		}
	}

	log.Println("Searching for nodes connected to 0...")
	visited := map[int]bool{}
	toVisit := []int{0}
	var current int
	for len(toVisit) > 0 {
		current = toVisit[len(toVisit)-1]
		toVisit = toVisit[:len(toVisit)-1]
		visited[current] = true
		for _, dest := range edges[current] {
			if !visited[dest] {
				toVisit = append(toVisit, dest)
			}
		}
	}

	return slices.Collect(maps.Keys(visited))
}

//
