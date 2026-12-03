package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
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
	grid := NewTextGrid(len(line))
	grid.AddRow(line)

	for scanner.Scan() {
		line = scanner.Text()
		grid.AddRow(line)
	}

	fmt.Println("Part 1 answer:", CountSquares(grid))
	fmt.Println("Part 2 answer:", CountSquaresWithSkew(grid))

}

type TextGrid struct {
	data  []string
	width int
}

func NewTextGrid(width int) *TextGrid {
	return &TextGrid{data: []string{}, width: width}
}

func (g *TextGrid) AddRow(line string) {
	if len(line) != g.width {
		log.Fatalf("Line %q width %d does not match grid width %d", line, len(line), g.width)
	}
	for _, text := range strings.Split(line, "") {
		g.data = append(g.data, text)
	}
}

func (g *TextGrid) GetVal(x, y int) string {
	offset := y * g.width
	return g.data[offset+x]
}

func (g *TextGrid) Width() int {
	return g.width
}

func (g *TextGrid) Height() int {
	return len(g.data) / g.width
}

func CountSquares(grid *TextGrid) int {
	maxWidth := slices.Min([]int{grid.Width(), grid.Height()})
	count := 0
	maxSkew := 0
	for width := 1; width <= maxWidth; width++ {
		count += countSizedSquares(width, maxSkew, grid)
	}
	return count
}

func CountSquaresWithSkew(grid *TextGrid) int {
	maxWidth := slices.Min([]int{grid.Width(), grid.Height()})
	count := 0
	var maxSkew int
	for width := 1; width <= maxWidth; width++ {
		maxSkew = width - 1
		count += countSizedSquares(width, maxSkew, grid)
	}
	return count
}

func countSizedSquares(size, maxSkew int, grid *TextGrid) int {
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
