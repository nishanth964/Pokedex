package main

import (
	"github.com/nishanth964/Pokedex/internal/pokecache"
	"time"
)

// JSON response structure for the PokeAPI /location-area endpoint
type locationAreasResp struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type locationPokemonResp struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

var pokeCache = pokecache.NewCache(5 * time.Minute)
