package main

import (
	"fmt"
)


func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex")
	fmt.Println("Usage")

	cmds := cfg.commands
	//apparently map iteration is random in go, wtf!
	for _, message := range(cmds) {
		fmt.Printf("%v: %v\n", message.name, message.description)


	}
	return nil

}

