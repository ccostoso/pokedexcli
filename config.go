package main

import (
	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

type config struct {
	commands             map[string]cliCommand
	pokeapiClient        pokeapi.Client
	pokecache            pokecache.Cache
	caughtPokemon        map[string]pokeapi.RespPokemon
	nextLocationsURL     *string
	previousLocationsURL *string
}
