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

func TestLegalChars(t *testing.T) {
	lines := []string{
		"L..",
		"F..",
		"L-J",
	}
	grid := buildGrid(lines)
	dirs := []vec.Vec2{vec.Up2, vec.Right2, vec.Left2}
	loc := vec.Vec2{1, 1}

	chars := getLegalChars(dirs, loc, grid)

	assert.Equal(t, []string{"J", "-"}, chars)
}
