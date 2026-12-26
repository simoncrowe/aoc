package grids

import "testing"

func TestTextGridDims(t *testing.T) {
	grid := NewTextGrid(3)
	grid.AddRow("abc")
	grid.AddRow("def")

	if grid.Width() != 3 || grid.Height() != 2 {
		t.Errorf("got %dx%d, want 3x2", grid.Width(), grid.Height())
	}
}

func TestTextGridGetVal(t *testing.T) {
	grid := NewTextGrid(3)
	grid.AddRow("abc")
	grid.AddRow("def")

	if got := grid.GetVal(2, 0); got != "c" {
		t.Errorf("GetVal(2, 0) = %q, want %q", got, "c")
	}
	if got := grid.GetVal(0, 1); got != "d" {
		t.Errorf("GetVal(0, 1) = %q, want %q", got, "d")
	}
}

func TestTextGridSetVal(t *testing.T) {
	grid := NewTextGrid(3)
	grid.AddRow("abc")
	grid.AddRow("def")

	grid.SetVal(0, 1, "q")
	if got := grid.GetVal(0, 1); got != "q" {
		t.Errorf("GetVal(0, 1) = %q, want %q", got, "d")
	}
}
