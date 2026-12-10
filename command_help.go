package main

import (
	"fmt"
)

// Prints available CLI commands using the commands stored in cfg
func commandHelp(cfg *config, args ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	// Loop over all registered commands; `_` ignores the map key since we only need the struct value
	for _, command := range cfg.commands {
		// Print each command indented with a tab, followed by its description
		fmt.Printf("\t%s: %s\n", command.name, command.description)
	}
	fmt.Println()

	// Return nil to signal the command completed without an error
	return nil
}
