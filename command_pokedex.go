package main

import (
	"fmt"
	"sort"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("No Pokémon have been caught yet.")
		return nil
	}

	caught := make([]CaughtPokemon, 0, len(cfg.caughtPokemon))
	for _, pokemon := range cfg.caughtPokemon {
		caught = append(caught, pokemon)
	}
	sort.Slice(caught, func(i, j int) bool {
		return caught[i].Order < caught[j].Order
	})

	fmt.Println("Caught Pokémon:")
	for i, pokemon := range caught {
		fmt.Printf("%d: %s\n", i+1, pokemon.Name)
	}

	return nil
}
