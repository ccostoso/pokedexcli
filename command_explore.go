package main

import (
	"encoding/json"
	"fmt"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("area name is required")
	}
	areaName := args[0]
	areaUrl := pokeapi.DefaultLocationAreaURL + areaName

	if cachedData, ok := cfg.pokecache.Get(areaUrl); ok {
		var areaResp pokeapi.RespAreaPokemonEncounters
		if err := json.Unmarshal(cachedData, &areaResp); err != nil {
			return err
		}

		for _, encounter := range areaResp.PokemonEncounters {
			fmt.Println(encounter.Pokemon.Name)
		}
	} else {
		areaResp, err := cfg.pokeapiClient.ListAreaPokemon(areaUrl)
		if err != nil {
			return err
		}

		data, err := json.Marshal(areaResp)
		if err != nil {
			return err
		}
		cfg.pokecache.Add(areaUrl, data)

		for _, encounter := range areaResp.PokemonEncounters {
			fmt.Println(encounter.Pokemon.Name)
		}
	}

	return nil
}
