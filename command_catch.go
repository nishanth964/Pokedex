package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: catch <pokemon>")
	}

	name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := fetchPokemon(name)
	if err != nil {
		return err
	}

	// Higher base experience means a lower chance of catching.
	catchChance := 100 - pokemon.BaseExperience/4

	if catchChance < 10 {
		catchChance = 10
	}

	roll := rand.Intn(100)

	if roll < catchChance {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}
