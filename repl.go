package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
)


func startRepl() {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		fmt.Printf("your first word was %v\n", cleanedInput[0])

	}


}


func cleanInput(text string) []string {
	// lowecase it all
	text = strings.ToLower(text)
	// splt string based on one or more whitespaces
	cleaned := strings.Fields(text)
	// how to cope with empty items gened by this?
	return cleaned
}
