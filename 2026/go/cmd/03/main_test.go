package main

import (
	"testing"
)

func TestCountSquaresSingle(t *testing.T) {
	grid := NewTextGrid(5)
	grid.AddRow("#.###")
	grid.AddRow(".##.#")
	grid.AddRow("##.##")
	grid.AddRow(".#.#.")
	grid.AddRow(".##.#")

	count := CountSquares(grid)

	expected := 1
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}
