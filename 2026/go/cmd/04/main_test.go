package main

import (
	"testing"
)

func TestScorePattern(t *testing.T) {
	testCases := []struct {
		name          string
		pattern       string
		full          string
		expectedScore int
	}{
		{"perfect_match", "ovyvo", "o??v???y", 8},
		{"partial_match", "bg", "??bg?v??", 7},
		{"trivial_match", "g", "??????", 6},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			score := scorePattern(tc.pattern, tc.full)
			if score != tc.expectedScore {
				t.Errorf("Expected score %d for pattern %q against text %q. Got %d", tc.expectedScore, tc.pattern, tc.full, score)
			}
		})
	}
}

func TestShortesPattern(t *testing.T) {
	testCases := []struct {
		name           string
		input          string
		expectedLength int
	}{
		{"three_repeated", "rgbrgbrgb", 3},
		{"one_illegible", "?rv", 2},
		{"many_illegible", "o??v???y", 5},
		{"four_central", "?bg?v??", 4},
		{"bees_for_everyone", "??b?????", 1},
		{"all_illegible", "?????", 1},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pattern := ShortestPattern(tc.input)
			if len(pattern) != tc.expectedLength {
				t.Errorf("Expected pattern length %d for text %q. Got %q", tc.expectedLength, tc.input, pattern)
			}
		})
	}
}
