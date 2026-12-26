package main

import (
	"testing"

	"github.com/simoncrowe/aoc/2026/go/internal/grids"
)

func TestCountSquaresOne(t *testing.T) {
	grid := grids.NewTextGrid(5)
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

func TestCountSquaresTwo(t *testing.T) {
	grid := grids.NewTextGrid(7)
	grid.AddRow("#...#..")
	grid.AddRow(".......")
	grid.AddRow("..#...#")
	grid.AddRow(".......")
	grid.AddRow("#...#..")
	grid.AddRow(".......")
	grid.AddRow("..#...#")

	count := CountSquares(grid)

	expected := 2
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}

func TestCountSquaresFive(t *testing.T) {
	grid := grids.NewTextGrid(5)
	grid.AddRow("#.#.#")
	grid.AddRow(".....")
	grid.AddRow("#.#.#")
	grid.AddRow(".....")
	grid.AddRow("#.#.#")

	count := CountSquares(grid)

	expected := 5
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}

func TestCountSquaresThirty(t *testing.T) {
	grid := grids.NewTextGrid(5)
	grid.AddRow("#####")
	grid.AddRow("#####")
	grid.AddRow("#####")
	grid.AddRow("#####")
	grid.AddRow("#####")

	count := CountSquares(grid)

	expected := 30
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}

func TestCountSquaresWithSkewSix(t *testing.T) {
	grid := grids.NewTextGrid(7)
	grid.AddRow("#..#..#")
	grid.AddRow(".......")
	grid.AddRow(".......")
	grid.AddRow("#..#..#")
	grid.AddRow(".......")
	grid.AddRow(".......")
	grid.AddRow("#..#..#")

	count := CountSquaresWithSkew(grid)

	expected := 6
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}

func TestCountSquaresWithSkewFive(t *testing.T) {
	grid := grids.NewTextGrid(5)
	grid.AddRow("#.###")
	grid.AddRow(".##.#")
	grid.AddRow("##.##")
	grid.AddRow(".#.#.")
	grid.AddRow(".##.#")

	count := CountSquaresWithSkew(grid)

	expected := 5
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}

func TestCountSquaresWithSkewMaxSevenBySeven(t *testing.T) {
	grid := grids.NewTextGrid(7)
	grid.AddRow("#######")
	grid.AddRow("#######")
	grid.AddRow("#######")
	grid.AddRow("#######")
	grid.AddRow("#######")
	grid.AddRow("#######")
	grid.AddRow("#######")

	count := CountSquaresWithSkew(grid)

	expected := 196
	if count != expected {
		t.Errorf("Expected %d, got %d", expected, count)
	}
}
