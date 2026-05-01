package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput((c.input))
		if len(c.expected) != len(actual) {
			t.Errorf("The lengths of the slices don't match: %v != %v", len(c.expected), len(actual))
		}
		for i, word := range actual {
			if c.expected[i] != word {
				t.Errorf("The words don't match: %v != %v", c.expected[i], word)
			}
		}
	}

}
