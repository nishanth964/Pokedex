package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Holds state shared across the REPL and command callbacks
type config struct {
	commands             map[string]cliCommand
	nextLocationsURL     *string
	previousLocationsURL *string
	pokedex              map[string]Pokemon
}

// Represents a single CLI command and its handler function
type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func startRepl(cfg *config) {
	// Set up a scanner once to read lines from standard input (the terminal)
	scanner := bufio.NewScanner(os.Stdin)

	// Loop forever
	for {

		fmt.Print("Pokedex > ")

		// Wait for user input; return if EOF (e.g., Ctrl+D) or a read error occurs
		if !scanner.Scan() {
			return
		}

		// Grab the typed line and normalize/split it into words
		words := cleanInput(scanner.Text())

		// Skip empty lines or whitespaces
		if len(words) == 0 {
			continue
		}

		// The first word is treated as the command name
		commandName := words[0]

		// Look up the command in the config map
		command, exists := cfg.commands[commandName]

		// Tell the user if the command isn't registered and prompt again
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		// Run the matched command callback and print any error it returns
		err := command.callback(cfg, words[1:]...)
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func cleanInput(text string) []string {
	// Convert input to lowercase so commands are case-insensitive
	text = strings.ToLower(text)
	// Split on whitespace and discard extra spaces
	words := strings.Fields(text)
	return words
}
