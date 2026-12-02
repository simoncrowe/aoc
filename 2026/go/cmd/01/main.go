package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type IdCount struct {
	Id    int
	Count int
}

func main() {
	counts := map[int]int{}
	file, err := os.Open("../input/01.txt")
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		lineVal, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		count, exists := counts[lineVal]
		if exists {
			counts[lineVal] = count + 1
		} else {
			counts[lineVal] = 1
		}
	}

	idCounts := []IdCount{}
	for id, count := range counts {
		idCounts = append(idCounts, IdCount{id, count})
	}

	slices.SortFunc(idCounts, func(i, j IdCount) int {
		if i.Count < j.Count {
			return -1
		} else if i.Count > j.Count {
			return 1
		} else {
			return 0
		}
	})

	idCountsDesc := make([]IdCount, len(idCounts))
	copy(idCountsDesc, idCounts)
	slices.Reverse(idCountsDesc)

	fmt.Println("Part 1 ID counts: ", idCountsDesc[:3])
	fmt.Println("Part 1 answer: ", MulIds(idCountsDesc[:3]))

	fmt.Println("Part 2 ID counts: ", idCounts[:3])
	fmt.Println("Part 2 answer: ", MulIds(idCounts[:3]))
}

func MulIds(idCounts []IdCount) int {
	result := 1
	for _, idCount := range idCounts {
		result *= idCount.Id
	}
	return result
}
