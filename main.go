package main

func main() {
	// Create a new config struct and get a pointer to it so shared state can be passed around
	cfg := &config{}

	// Initialize the map of available commands keyed by command name
	cfg.commands = map[string]cliCommand{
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

	// Start the REPL loop and pass in the config pointer
	startRepl(cfg)
}