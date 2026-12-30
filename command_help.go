package main

import (
	"fmt"

)


func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex")
	fmt.Println("Usage")

	cmds := getCommands() 
//	cmds := cfg.commands
	for _, message := range(cmds) {
		fmt.Printf("%v: %v\n", message.name, message.description)


	}
	return nil

}

