package main

import (
	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

type config struct {
	commands             map[string]cliCommand
	pokeapiClient        pokeapi.Client
	pokecache            pokecache.Cache
	caughtPokemon        map[string]CaughtPokemon
	nextLocationsURL     *string
	previousLocationsURL *string
}

// CaughtPokemon tracks catch order alongside the API data, since map iteration order is randomized
type CaughtPokemon struct {
	pokeapi.RespPokemon
	Order int
}
