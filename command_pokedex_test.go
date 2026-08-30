package main

import (
	"strings"
	"testing"
	"time"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

func TestCommandPokedex(t *testing.T) {
	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5 * time.Second),
		pokecache:     pokecache.NewCache(5 * time.Minute),
		caughtPokemon: make(map[string]CaughtPokemon),
	}

	cases := []struct {
		input    string
		setup    func()
		expected string
	}{
		{
			input:    "pokedex",
			expected: "No Pokémon have been caught yet.",
		},
		{
			input: "pokedex",
			setup: func() {
				cfg.caughtPokemon["pikachu"] = CaughtPokemon{RespPokemon: pokeapi.RespPokemon{Name: "pikachu"}}
			},
			expected: "Caught Pokémon:\n1: pikachu",
		},
	}

	for _, c := range cases {
		if c.setup != nil {
			c.setup()
		}

		output := captureStdout(t, func() {
			var err error
			switch c.input {
			case "pokedex":
				err = commandPokedex(cfg)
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
