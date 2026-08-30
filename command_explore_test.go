package main

import (
	"strings"
	"testing"
	"time"

	"github.com/ccostoso/pokedexcli/internal/pokeapi"
	"github.com/ccostoso/pokedexcli/internal/pokecache"
)

func TestCommandExplore(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			input: "explore canalave-city-area",
			expected: `tentacool
tentacruel
staryu
magikarp
gyarados
wingull
pelipper
shellos
gastrodon
finneon
lumineon`,
		},
	}

	cfg := &config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5 * time.Second),
		pokecache:     pokecache.NewCache(5 * time.Minute),
	}

	for _, c := range cases {
		output := captureStdout(t, func() {
			var err error
			switch c.input {
			case "explore canalave-city-area":
				err = commandExplore(cfg, "canalave-city-area")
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
