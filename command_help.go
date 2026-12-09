package main

import (
	"fmt"
)

func commandHelp(cfg *config) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, command := range cfg.commands {
		fmt.Printf("\t%s: %s\n", command.name, command.description)
	}
	fmt.Println()
	return nil
}
