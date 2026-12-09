package main

import "testing"

// Tests cleanInput against a table of sample raw inputs and expected word slices
func TestCleanInput(t *testing.T) {
	// Define test cases as a slice of anonymous structs
	cases := []struct {
		input    string
		expected []string
	}{
		// Extra leading, trailing, and middle spaces should be trimmed/collapsed
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// Mixed uppercase/lowercase words should all become lowercase
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		// Single capitalized word should become lowercase in a one-element slice
		{
			input:    "Pikachu",
			expected: []string{"pikachu"},
		},
	}

	// Run cleanInput for each test case
	for _, c := range cases {
		actual := cleanInput(c.input)

		// Check slice length first so indexing in the inner loop is safe
		if len(actual) != len(c.expected) {
			t.Errorf("expected length %d, got %d", len(c.expected), len(actual))
			continue
		}

		// Compare each word at index i against the expected word
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("expected %q, got %q", c.expected[i], actual[i])
			}
		}
	}
}
