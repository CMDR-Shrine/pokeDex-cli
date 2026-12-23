package main

import (
	"strings"
)



func cleanInput(text string) []string {
	var cleaned []string
	// lowecase it all
	text = strings.ToLower(text)
	// splt string based on one or more whitespaces
	cleaned = strings.Fields(text)
	// how to cope with empty items gened by this?
	return cleaned
}
