package main

import (
	"strings"
	"testing"
	"time"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

func TestCommandInspect(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			input: "inspect pidgey",
			expected: `Name: pidgey
Height: 3
Weight: 18
Stats:
  -hp: 40
  -attack: 45
  -defense: 40
  -special-attack: 35
  -special-defense: 35
  -speed: 56
Types:
  - normal
  - flying`,
		},
	}

	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5 * time.Second),
		pokecache:     pokecache.NewCache(5 * time.Minute),
		caughtPokemon: make(map[string]CaughtPokemon),
	}

	cfg.caughtPokemon["pidgey"] = CaughtPokemon{
		RespPokemon: pokeapi.RespPokemon{
			Name:           "pidgey",
			Height:         3,
			Weight:         18,
			BaseExperience: 50,
			Stats: []pokeapi.Stat{
				{Stat: pokeapi.NamedAPIResource{Name: "hp"}, BaseStat: 40},
				{Stat: pokeapi.NamedAPIResource{Name: "attack"}, BaseStat: 45},
				{Stat: pokeapi.NamedAPIResource{Name: "defense"}, BaseStat: 40},
				{Stat: pokeapi.NamedAPIResource{Name: "special-attack"}, BaseStat: 35},
				{Stat: pokeapi.NamedAPIResource{Name: "special-defense"}, BaseStat: 35},
				{Stat: pokeapi.NamedAPIResource{Name: "speed"}, BaseStat: 56},
			},
			Types: []pokeapi.Type{
				{Type: pokeapi.NamedAPIResource{Name: "normal"}},
				{Type: pokeapi.NamedAPIResource{Name: "flying"}},
			},
		},
	}

	for _, c := range cases {
		output := captureStdout(t, func() {
			var err error
			switch c.input {
			case "inspect pidgey":
				err = commandInspect(cfg, "pidgey")
			default:
				t.Fatalf("unrecognized command %q", c.input)
			}
			if err != nil {
				t.Errorf("%s returned error: %v", c.input, err)
			}
		})

		actual := strings.TrimRight(output, "\n")
		if actual != c.expected {
			t.Errorf("%s output = %q; want %q", c.input, actual, c.expected)
		}
	}
}
