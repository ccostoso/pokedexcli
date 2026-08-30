package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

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

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		words := cleanInput(input)

		if len(words) > 0 {
			command := words[0]
			if cmd, exists := cfg.commands[command]; exists {
				err := cmd.callback(cfg, words[1:]...)
				if err != nil {
					fmt.Println("Error:", err)
				}
			} else {
				fmt.Println("Unknown command:", command)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokédex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays a list of Pokémon locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous list of Pokémon locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a specific location in the Pokédex",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokémon in the Pokédex",
			callback:    commandCatch,
		},
	}
}

// cleanInput takes a string and returns a slice of strings separated by whitespace. It also removes any leading or trailing whitespace from the input string.
func cleanInput(text string) []string {
	// strings.TrimSpace removes leading and trailing whitespace from the input string.
	text = strings.TrimSpace(text)
	// strings.ToLower converts the input string to lowercase.
	text = strings.ToLower(text)
	// strings.Fields splits the input string into a slice of strings based on whitespace.
	return strings.Fields(text)
}
