package repl

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
	}
	for _, v := range cases {
		actual := cleanInput(v.input)
		for i := range actual {
			word := actual[i]
			expectedWord := v.expected[i]
			if word != expectedWord {
				t.Errorf("function return and case are different. Expected : %s. Got : %s", expectedWord, word)
			}
		}
	}
}
