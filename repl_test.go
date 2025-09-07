package main

import "testing"

func TestCleanInput(t *testing.T){
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "   hello  world   ",
			expected: []string{"hello", "world"},
		},
		{
			input: "singleword",
			expected: []string{"singleword"},
		},
		{
			input: "upper LOWER MiXeD",
			expected: []string{"upper", "lower", "mixed"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("Text does not match. expected: %s, actual: %s", c.expected[i], actual[i])
			}
		}
	}
}
