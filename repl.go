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

func startRepl(*config) {

	// supported cmds
	cmdRegistry := map[string]cliCommand {
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,

		},
		"help": {
			name: "help",
			description: "Get asistance on how the cli works",
			callback: commandHelp,
		},


	}


	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		cleanedInput := cleanInput(input)


		
		name := cleanedInput[0]

		command, ok := cmdRegistry[name]

		if !ok {
			fmt.Printf("Unknown command")
			continue

		}
		err := command.callback()

		if err != nil {
			fmt.Printf("uh oh command callback returned with error %v/n", err)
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
