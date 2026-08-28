package main

import (
	"fmt"
)

func commandMap(cfg *config) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.previousLocationsURL = locationsResp.Previous

	for i, area := range locationsResp.Results {
		fmt.Printf("%d: %s\n", i+1, area.Name)
	}

	return nil
}

func commandMapb(cfg *config) error {
	if cfg.previousLocationsURL == nil {
		fmt.Println("No previous page available.")
		return nil
	}

	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.previousLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.previousLocationsURL = locationsResp.Previous

	for i, area := range locationsResp.Results {
		fmt.Printf("%d: %s\n", i+1, area.Name)
	}

	return nil
}
