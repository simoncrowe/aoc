package main

import (
	"testing"
)

func TestMaximiseDistance(t *testing.T) {
	testCases := []struct {
		input        string
		expectedDist int
	}{
		{"rybryb", 32},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result := MaximiseDistance(tc.input)
			dist := SolveDistance("r", result)
			if dist != tc.expectedDist {
				t.Errorf("%s: expected %d, got %d", tc.input, dist, tc.expectedDist)
			}
		})
	}
}
