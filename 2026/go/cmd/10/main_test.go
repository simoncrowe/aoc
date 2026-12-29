package main

import (
	"github.com/simoncrowe/aoc/2026/go/internal/grids"
	"github.com/simoncrowe/aoc/2026/go/internal/vec"
	"github.com/stretchr/testify/assert"
	"testing"
)

func buildGrid(lines []string) *grids.TextGrid {
	grid := grids.NewTextGrid(len(lines[0]))
	// Flipped Y axis
	for i := len(lines) - 1; i >= 0; i-- {
		grid.AddRow(lines[i])
	}
	return grid
}

func TestGetPrintDuration(t *testing.T) {
	lines := []string{
		"F-7",
		"|#|",
		"L-J",
	}
	grid := buildGrid(lines)

	duration := getPrintDuration(grid)

	expected := 50104
	if duration != expected {
		t.Errorf("Expected %d; got %d", expected, duration)
	}
}
