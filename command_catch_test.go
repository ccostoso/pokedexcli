package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

func TestCommandCatch(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input: "catch pikachu",
			expected: []string{
				"Throwing a Pokeball at pikachu...\nYou caught pikachu!",
				"Throwing a Pokeball at pikachu...\npikachu escaped!",
			},
		},
	}

	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5 * time.Second),
		pokecache:     pokecache.NewCache(5 * time.Minute),
		caughtPokemon: make(map[string]pokeapi.RespPokemon),
	}

	for _, c := range cases {
		output := captureStdout(t, func() {
			var err error
			switch c.input {
			case "catch pikachu":
				err = commandCatch(cfg, "pikachu")
			default:
				t.Fatalf("unrecognized command %q", c.input)
			}
			if err != nil {
				t.Errorf("%s returned error: %v", c.input, err)
			}
		})

		actual := strings.TrimRight(output, "\n")
		if !slices.Contains(c.expected, actual) {
			t.Errorf("%s output = %q; want one of %q", c.input, actual, c.expected)
		}
	}
}
