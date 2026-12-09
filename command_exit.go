package main

import (
	"fmt"
	"os"
)

func commandExit(cfg *config) error {
	fmt.Println()
	fmt.Print("Closing the Pokedex... Goodbye!\n\n")
	os.Exit(0)
	return nil
}
