package main

import (
	"testing"
)

func TestParseOp(t *testing.T) {
	testCases := []struct {
		name     string
		opSpec   string
		input    string
		expected string
	}{}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			op, err := ParseOp(tc.opSpec)
			if err != nil {
				t.Error(err)
			}
			result := op(tc.input)
			if result != tc.expected {
				t.Errorf("Expected result %q for operation %q on %q. Got %q", tc.expected, tc.opSpec, tc.input, result)
			}
		})
	}
}
