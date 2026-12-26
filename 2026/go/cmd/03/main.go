package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/simoncrowe/aoc/2026/go/internal/grids"
)

const Occupied string = "#"

func main() {
	file, err := os.Open("../input/03.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()
	grid := grids.NewTextGrid(len(line))
	grid.AddRow(line)

	for scanner.Scan() {
		line = scanner.Text()
		grid.AddRow(line)
	}

	fmt.Println("Part 1 answer:", CountSquares(grid))
	fmt.Println("Part 2 answer:", CountSquaresWithSkew(grid))

}

func CountSquares(grid *grids.TextGrid) int {
	maxWidth := slices.Min([]int{grid.Width(), grid.Height()})
	count := 0
	maxSkew := 0
	for width := 1; width <= maxWidth; width++ {
		count += countSizedSquares(width, maxSkew, grid)
	}
	return count
}

func CountSquaresWithSkew(grid *grids.TextGrid) int {
	maxWidth := slices.Min([]int{grid.Width(), grid.Height()})
	count := 0
	var maxSkew int
	for width := 1; width <= maxWidth; width++ {
		maxSkew = width - 1
		count += countSizedSquares(width, maxSkew, grid)
	}
	return count
}

func countSizedSquares(size, maxSkew int, grid *grids.TextGrid) int {
	count := 0
	for x := 0; x < grid.Width()-size; x++ {
		for y := 0; y < grid.Height()-size; y++ {
			for s := 0; s <= maxSkew; s++ {
				if grid.GetVal(x+s, y) == Occupied &&
					grid.GetVal(x, y+size-s) == Occupied &&
					grid.GetVal(x+size-s, y+size) == Occupied &&
					grid.GetVal(x+size, y+s) == Occupied {
					count++
				}
			}
		}
	}
	return count
}
