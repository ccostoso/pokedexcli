package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commands map[string]cliCommand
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
				err := cmd.callback(cfg)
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
	callback    func(cfg *config) error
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
			description: "Exit the Pokedex",
			callback:    commandExit,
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
