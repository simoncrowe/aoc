package main

import (
	"fmt"
	"testing"
)

func TestTriRoot(t *testing.T) {
	testCases := []struct {
		input    int
		expected int
	}{
		{1, 1},
		{2, 1},
		{3, 2},
		{6, 3},
		{10, 4},
		{15, 5},
	}
	for _, tc := range testCases {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			result := triRoot(tc.input)
			if result != tc.expected {
				t.Errorf("Expected result %d for  triRoot(%d). Got %d", tc.expected, tc.input, result)
			}
		})
	}
}

func TestComputeLetter(t *testing.T) {
	testCases := []struct {
		seed     string
		input    int
		expected string
	}{
		{"abcde", 10, "d"},
		{"abcde", 45, "e"},
		{"abcde", 46, "a"},
		{"abcde", 50, "e"},
		{"abcde", 51, "a"},
		{"snfmqphd", 1679, "f"},
		{"snfmqphd", 1680, "h"},
	}
	for _, tc := range testCases {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			result := computeLetter(tc.seed, tc.input)
			if result != tc.expected {
				t.Errorf("Expected result %q for computeletter(%q, %d). Got %q", tc.expected, tc.seed, tc.input, result)
			}
		})
	}
}
