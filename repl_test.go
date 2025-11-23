package main

import (
	"testing"
)

func TestParseCommand(t *testing.T) {
	cases := []struct{
		when string
		input []string
		expected1 string
		expected2 string
	}{
		{
			when: "normal-input",
			input: []string{"hello","world"},
			expected1: "hello",
			expected2: "",
		},
		{
			when: "explore",
			input: []string{"explore","hello","world"},
			expected1: "explore",
			expected2: "hello",
		},
		{
			when: "explore",
			input: []string{"explore"},
			expected1: "explore",
			expected2: "",
		},
	}

	for _, c := range cases {
		if c.when == "normal-input" {
			t.Run(c.when, func (t *testing.T) {
				actual1, actual2 := parseCommand(c.input)

				if actual1 != c.expected1 {
					t.Errorf("command - input: %v - actual: %s - expected: %s", c.input, actual1, c.expected1)
				}

				if actual2 != "" {
					t.Error("expecting params to be empty")
				}
			})
		}

		if c.when == "explore" {
			t.Run(c.when, func (t *testing.T) {
				actual1, actual2 := parseCommand(c.input)
				inputLen := len(c.input)

				if inputLen >= 1 && actual2 != c.expected2 {
					t.Error("params is not the same")
				}

				if inputLen == 1 && actual1 != c.expected1 {
					t.Error("should only be command")
				}
			})
		}
	}
}

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  ",
			expected: []string{},
		},
		{
			input:    "  hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  HellO  World  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) returned %d words, expected %d (%v)", c.input, len(actual), len(c.expected), actual)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("input: %v, actual: %v, expected: %v", c.input, actual, c.expected)
			}
		}
	}
}
