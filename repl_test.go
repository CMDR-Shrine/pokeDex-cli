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

			input: "  hello world  ",
			expected: []string{"hello", "world"},
		},

		{
			input: "               hello           world",
			expected: []string{"hello", "world"},

		},
		{	
			input: "",
			expected: []string{},
		},

		{
			input: "hello hello hello heloo                     ",
			expected: []string{"hello", "hello", "hello", "heloo"},

		},

	}

	// cases complete

	for _, c := range cases {
		actual := cleanInput(c.input)
		desired := c.expected
		lenActual := len(actual)
		lenDesired := len(desired)
		if lenActual != lenDesired {
			// not sure if this is correct, is there a testing version of this?
			t.Errorf("the field count of '%d' does not match desired count of '%d'",lenActual, lenDesired)
			continue
		}

		for i := range actual {
			// yes i could use _ to replace word, but its less explicit for me
			word := actual[i]
			expectedWord := c.expected[i]


			if word != expectedWord {

				t.Errorf("Seems we tripped up on a word! Word: %v Expected: %v", word, expectedWord)
				continue

			}



		}

	}

}
