package main

import (
	"time"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	pokeCache := pokecache.NewCache(5 * time.Minute)
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeClient,
		pokecache:     pokeCache,
		caughtPokemon: map[string]pokeapi.RespPokemon{},
		// STILL NEED TO ADD POKEDEX FOR CAUGHT POKEMON!!!
	}

	startRepl(cfg)
}
