package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "	hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    " ",
			expected: []string{},
		},
		{
			input:    "Hello WORLD",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello, World what's up",
			expected: []string{"hello,", "world", "what's", "up"},
		},
		{
			input:    "Charmander Bulbasur PIKACHU",
			expected: []string{"charmander", "bulbasur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("lengthes of actual(%v) and expected(%v) don't match", len(actual), len(c.expected))
		}
		for i, word := range actual {
			if word != c.expected[i] {
				t.Errorf(`actual and expected mismatch
			actual: %v
			expected: %v
			`, actual, c.expected[i])
			}
		}
	}
}
