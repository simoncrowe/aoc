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
	}{
		{"insert_with_zero", "[5]", "0", "5"},
		{"insert_after", "[7]", "23", "237"},
		{"mul_zero", "[*2]", "0", "0"},
		{"mul_single_digit", "[*2]", "4", "8"},
		{"mul_multiple_digits", "[*8]", "32", "256"},
		{"div_exact", "[/8]", "32", "4"},
		{"div_inexact", "[/3]", "44", "14"},
		{"replace", "[3->8]", "510334", "510884"},
		{"octal", "[oct]", "12", "14"},
		{"backspace_single_digit", "[bksp]", "9", "0"},
		{"backspace_multi_digit", "[bksp]", "8008", "800"},
	}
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
