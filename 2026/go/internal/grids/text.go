package grids

import (
	"fmt"
	"log"
	"strings"
)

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

func (g *TextGrid) SetVal(x, y int, val string) {
	if len(val) != 1 {
		log.Fatalf("Bad value: %q. Must comprise one character.", val)
	}
	offset := y * g.width
	g.data[offset+x] = val
}

func (g *TextGrid) Width() int {
	return g.width
}

func (g *TextGrid) Height() int {
	return len(g.data) / g.width
}

func (g *TextGrid) InBounds(x, y int) bool {
	if x < 0 || x >= g.Width() || y < 0 || y >= g.Height() {
		return false
	}
	return true
}

func (g *TextGrid) Print() {
	for r := g.Height() - 1; r >= 0; r-- {
		offset := r * g.width
		line := g.data[offset : offset+g.width]
		fmt.Println(strings.Join(line, ""))
	}
}

func (g *TextGrid) Copy() *TextGrid {
	n := NewTextGrid(g.width)
	for r := 0; r < g.Height(); r++ {
		offset := r * g.width
		line := g.data[offset : offset+g.width]
		n.AddRow(strings.Join(line, ""))
	}
	return n
}
