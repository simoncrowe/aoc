package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	//	"slices"
	"strings"
)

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

	fmt.Println("Part 1 answer:", grid.data)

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
	return 1
}
