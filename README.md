# Pokedex
A command-line Pokedex built with Go using the PokéAPI.

# Pokedex CLI
A command-line Pokedex built with **Go** using the [PokéAPI](https://pokeapi.co/).

## Features

- **Explore locations:** Browse location areas in the Pokémon world.
- **Discover Pokémon:** Find which Pokémon can be encountered in a location.
- **Catch Pokémon:** Attempt to catch Pokémon using a probability-based catching system.
- **Inspect Pokémon:** View details of Pokémon you've caught, including height, weight, stats, and types.
- **Pokedex:** View your collection of caught Pokémon.
- **Caching:** Cache API responses to reduce unnecessary HTTP requests.

## Commands

| Command | Description |
|---|---|
| `help` | Display available commands |
| `exit` | Exit the Pokedex |
| `map` | Display the next 20 location areas |
| `mapb` | Display the previous 20 location areas |
| `explore <area>` | Explore a location and discover its Pokémon |
| `catch <pokemon>` | Attempt to catch a Pokémon |
| `inspect <pokemon>` | View details of a caught Pokémon |
| `pokedex` | List all caught Pokémon |

## Getting Started

### Clone the repository

```bash
git clone https://github.com/nishanth964/Pokedex.git
cd Pokedex
```

### Run the application

```bash
go run .
```

## Codebase Architecture
[![Architecture diagram of nishanth964/pokedex](https://gitdiagram.com/nishanth964/pokedex/diagram.png)](https://gitdiagram.com/nishanth964/pokedex?utm_source=readme&utm_medium=picture)

## Technologies Used

- **Go** – Application logic and CLI implementation.
- **PokéAPI** – Pokémon and location data.
- **HTTP** – Communicating with the API.
- **JSON** – Parsing API responses.
- **Go maps and structs** – Managing Pokémon data and the Pokedex.
- **Goroutines and mutexes** – Background cache cleanup and concurrent cache access.

## Concepts Practiced

This project provided hands-on experience with:

- Building a REPL (Read-Eval-Print Loop).
- Working with HTTP requests and REST APIs.
- JSON unmarshalling.
- Pagination.
- Caching API responses.
- Goroutines and concurrency.
- Mutexes and synchronization.
- Maps, structs, slices, and variadic functions.
- Error handling and Go project organization.

---

**Data provided by [PokéAPI](https://pokeapi.co/).**
