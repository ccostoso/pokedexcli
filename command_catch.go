package main

import (
	"encoding/json"
	"fmt"
	"math/rand"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, args ...string) error {
	// Check if the user provided a Pokémon name
	if len(args) == 0 {
		return fmt.Errorf("pokemon name is required")
	}

	// Get the Pokémon name from the command arguments if provided
	pokemonName := args[0]
	pokemonURL := pokeapi.DefaultPokemonURL + pokemonName

	// Fetch the Pokémon data (either from cache or API)
	pokemon, err := fetchPokemon(cfg, pokemonURL)
	if err != nil {
		return err
	}

	// Simulate the catching process
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	if tryCatch(pokemon.BaseExperience) {
		fmt.Printf("You caught %s!\n", pokemonName)
		// Preserve the original catch order if this Pokémon was already caught before
		order := len(cfg.caughtPokemon)
		if existing, ok := cfg.caughtPokemon[pokemonName]; ok {
			order = existing.Order
		}
		cfg.caughtPokemon[pokemonName] = CaughtPokemon{RespPokemon: pokemon, Order: order}
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}

// fetchPokemon returns cached data if present, otherwise fetches from the API and caches the result
func fetchPokemon(cfg *config, pokemonURL string) (pokeapi.RespPokemon, error) {
	// Check if the Pokémon data is already cached
	if cachedData, ok := cfg.pokecache.Get(pokemonURL); ok {
		var pokemon pokeapi.RespPokemon
		if err := json.Unmarshal(cachedData, &pokemon); err != nil {
			return pokeapi.RespPokemon{}, fmt.Errorf("failed to unmarshal cached data: %w", err)
		}
		return pokemon, nil
	}

	// Fetch the Pokémon data from the API if not already cached
	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonURL)
	if err != nil {
		return pokeapi.RespPokemon{}, fmt.Errorf("failed to fetch pokemon data: %w", err)
	}

	// Marshal fetched data and store it in the cache
	data, err := json.Marshal(pokemon)
	if err != nil {
		return pokeapi.RespPokemon{}, fmt.Errorf("failed to marshal pokemon data: %w", err)
	}
	cfg.pokecache.Add(pokemonURL, data)

	return pokemon, nil
}

// tryCatch determines if a Pokémon is caught based on its base experience
func tryCatch(baseExperience int) bool {
	chance := 0.95 - ((float64(baseExperience)-20.0)/615.0)*0.75
	diceRoll := rand.Float64()
	return diceRoll < chance
}
