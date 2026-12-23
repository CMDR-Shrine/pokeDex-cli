package main


import (
	"testing"

)
func TestCleanINput(t *testing.T) {

	cases := []struct {
		input string
		expected []string


	}{
		{
		input: " hello world ",
		expected: []string{"hello", "world"},
	},

}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {

			t.Errorf("Seems this aint it chief, actual does not match the cases!")
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if expectedWord != word {
				t.Errorf("hmmm expected word %v did not match actual %v", expectedWord, word)
				continue
			}

		}

	}

}
