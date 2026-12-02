package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {

	file, err := os.Open("../input/02.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var input string
	for scanner.Scan() {
		input = scanner.Text()
	}

	fmt.Println("Part 1 answer:", SolveDistance("r", input))
	fmt.Println("Part 2 answer:", SolveDistance("r", MaximiseDistance(input)))

}

func next(current string) string {
	return map[string]string{
		"r": "o",
		"o": "y",
		"y": "g",
		"g": "b",
		"b": "v",
		"v": "r",
	}[current]
}

func SolveDistance(start string, input string) int {
	stepCount := 0
	current := start
	for _, match := range strings.Split(input, "") {
		for {
			stepCount++
			current = next(current)
			if current == match {
				break
			}
		}
	}
	return stepCount
}

func MaximiseDistance(input string) string {
	choices := strings.Split(input, "")
	output := []string{}
	current := "r"
	for len(choices) > 0 {
		log.Println("Choices ", choices)
		choice := slices.MaxFunc(choices, func(a, b string) int {
			aDist := SolveDistance(current, a)
			bDist := SolveDistance(current, b)
			if aDist < bDist {
				return -1
			} else if aDist > bDist {
				return 1
			} else {
				return 0
			}
		})
		log.Println("Chose ", choice)
		for idx, val := range choices {
			if val == choice {
				choices = slices.Delete(choices, idx, idx+1)
				log.Println("Deleted ", choice, "from choices.")
				break
			}
		}
		output = append(output, choice)
		current = choice
	}
	return strings.Join(output, "")
}
