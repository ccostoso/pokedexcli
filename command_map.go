package main

import (
	"encoding/json"
	"fmt"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config, args ...string) error {
	var locationsResp pokeapi.RespShallowLocations

	// Cache key must reflect the specific page being requested, not a fixed name
	cacheKey := pokeapi.DefaultLocationAreaURL
	if cfg.nextLocationsURL != nil {
		cacheKey = *cfg.nextLocationsURL
	}

	if cachedData, ok := cfg.pokecache.Get(cacheKey); ok {
		if err := json.Unmarshal(cachedData, &locationsResp); err != nil {
			return err
		}
	} else {
		var err error
		locationsResp, err = cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
		if err != nil {
			return err
		}

		data, err := json.Marshal(locationsResp)
		if err != nil {
			return err
		}
		cfg.pokecache.Add(cacheKey, data)
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.previousLocationsURL = locationsResp.Previous

	for i, area := range locationsResp.Results {
		fmt.Printf("%d: %s\n", i+1, area.Name)
	}

	return nil
}

func commandMapb(cfg *config, args ...string) error {
	var locationsResp pokeapi.RespShallowLocations

	if cfg.previousLocationsURL == nil {
		fmt.Println("No previous page available.")
		return nil
	}

	// Cache key must reflect the specific page being requested, not a fixed name
	cacheKey := pokeapi.DefaultLocationAreaURL
	if cfg.previousLocationsURL != nil {
		cacheKey = *cfg.previousLocationsURL
	}

	if cachedData, ok := cfg.pokecache.Get(cacheKey); ok {
		if err := json.Unmarshal(cachedData, &locationsResp); err != nil {
			return err
		}
	} else {
		var err error
		locationsResp, err = cfg.pokeapiClient.ListLocations(cfg.previousLocationsURL)
		if err != nil {
			return err
		}

		data, err := json.Marshal(locationsResp)
		if err != nil {
			return err
		}
		cfg.pokecache.Add(cacheKey, data)
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.previousLocationsURL = locationsResp.Previous

	for i, area := range locationsResp.Results {
		fmt.Printf("%d: %s\n", i+1, area.Name)
	}

	return nil
}
