package main

import (
	"strings"
	"bufio"
	"fmt"
	"os")

type cliCommand struct {
		name string
		description string
		callback func(*config) error
	}

type config struct {
	commands map[string]cliCommand
}


func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}

func startRepl(cfg *config) {


	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		if len(input) == 0 {
			continue
		}


		cleanedInput := cleanInput(input)


		
		name := cleanedInput[0]

		command, ok := cfg.commands[name]

		if !ok {
			fmt.Printf("Unknown command")
			continue

		}
		err := command.callback(cfg)

		if err != nil {
			fmt.Printf("uh oh command callback returned with error %v\n", err)
			continue

		}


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
