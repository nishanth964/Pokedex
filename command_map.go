package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Fetches and prints the next page of 20 location areas.
func commandMap(cfg *config, args ...string) error {
	// Default to page 1 unless nextLocationsURL is already set.
	url := "https://pokeapi.co/api/v2/location-area"
	if cfg.nextLocationsURL != nil {
		url = *cfg.nextLocationsURL
	}

	areasResp, err := fetchLocationAreas(url)
	if err != nil {
		return err
	}

	// Save pagination URLs for subsequent map / mapb calls.
	cfg.nextLocationsURL = areasResp.Next
	cfg.previousLocationsURL = areasResp.Previous

	// Print each location area name.
	for _, area := range areasResp.Results {
		fmt.Println(area.Name)
	}

	return nil
}

// Fetches and prints the previous page of 20 location areas.
func commandMapb(cfg *config, args ...string) error {
	// Guard against going back before the first page.
	if cfg.previousLocationsURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	areasResp, err := fetchLocationAreas(*cfg.previousLocationsURL)
	if err != nil {
		return err
	}

	// Update pagination URLs after moving backward.
	cfg.nextLocationsURL = areasResp.Next
	cfg.previousLocationsURL = areasResp.Previous

	// Print each location area name.
	for _, area := range areasResp.Results {
		fmt.Println(area.Name)
	}

	return nil
}

// Sends a GET request to PokeAPI and unmarshals the JSON response.
func fetchLocationAreas(url string) (locationAreasResp, error) {
	// Check the cache first.
	if data, ok := pokeCache.Get(url); ok {
		fmt.Println("Cache hit:", url)

		var areasResp locationAreasResp
		if err := json.Unmarshal(data, &areasResp); err != nil {
			return locationAreasResp{}, err
		}

		return areasResp, nil
	}

	// Cache miss: make a network request.
	fmt.Println("Network request:", url)

	res, err := http.Get(url)
	if err != nil {
		return locationAreasResp{}, err
	}
	defer res.Body.Close()

	// Treat non-2xx HTTP responses as errors.
	if res.StatusCode > 299 {
		return locationAreasResp{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return locationAreasResp{}, err
	}

	var areasResp locationAreasResp
	if err := json.Unmarshal(data, &areasResp); err != nil {
		return locationAreasResp{}, err
	}

	// Cache only successfully decoded responses.
	pokeCache.Add(url, data)

	return areasResp, nil
}

func fetchLocationPokemon(area string) (locationPokemonResp, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", area)

	// Check cache first.
	if data, ok := pokeCache.Get(url); ok {
		var result locationPokemonResp
		if err := json.Unmarshal(data, &result); err != nil {
			return locationPokemonResp{}, err
		}
		return result, nil
	}

	// Make API request on cache miss.
	res, err := http.Get(url)
	if err != nil {
		return locationPokemonResp{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return locationPokemonResp{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return locationPokemonResp{}, err
	}

	var result locationPokemonResp
	if err := json.Unmarshal(data, &result); err != nil {
		return locationPokemonResp{}, err
	}

	// Cache the successful response.
	pokeCache.Add(url, data)

	return result, nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: explore <location-area>")
	}

	area := args[0]

	fmt.Printf("Exploring %s...\n", area)

	pokemonResp, err := fetchLocationPokemon(area)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, encounter := range pokemonResp.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}
