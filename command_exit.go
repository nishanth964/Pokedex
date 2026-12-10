package main

import (
	"fmt"
	"os"
)

// Exits the Pokedex CLI cleanly
func commandExit(cfg *config, args ...string) error {
	// Print a leading blank line for spacing
	fmt.Println()
	// Print the goodbye message followed by two newlines
	fmt.Print("Closing the Pokedex... Goodbye!\n\n")
	// Terminate the program immediately with exit status 0 (success)
	os.Exit(0)
	// Unreachable after os.Exit(0), included to satisfy the error return type
	return nil
}
