package main

import (
	"fmt"
	"github.com/simoncrowe/aoc/2026/go/internal/grids"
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

func TestShortesPathsSinglePath(t *testing.T) {
	testCases := []struct {
		name    string
		lines   []string
		pathLen int
	}{
		{
			"down_and_right",
			[]string{
				"#######",
				"#@#...#",
				"#.#.#.#",
				"#...#.#",
				"#.#####",
				"#....S#",
				"#######",
			},
			9,
		},
		{
			"right_and_down",
			[]string{
				"#######",
				"#@....#",
				"#.###.#",
				"#.#.#.#",
				"#.#.#.#",
				"#...#S#",
				"#######",
			},
			9,
		},
		{
			"s_shaped",
			[]string{
				"#######",
				"#@....#",
				"#.#####",
				"#.#...#",
				"#.#.#.#",
				"#...#S#",
				"#######",
			},
			13,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			grid := buildGrid(tc.lines)
			g := buildGraph(grid)

			paths := shortestPaths(g)

			assert.Equal(t, 1, len(paths), "There should only be one solved path")
			assert.Equal(t, tc.pathLen, len(paths[0]), fmt.Sprintf("Unexpected length for path: %v", paths[0]))
		})
	}
}
