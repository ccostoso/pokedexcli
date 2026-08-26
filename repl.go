package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// cleanInput takes a string and returns a slice of strings separated by whitespace. It also removes any leading or trailing whitespace from the input string.
func cleanInput(text string) []string {
	// strings.TrimSpace removes leading and trailing whitespace from the input string.
	text = strings.TrimSpace(text)
	// strings.ToLower converts the input string to lowercase.
	text = strings.ToLower(text)
	// strings.Fields splits the input string into a slice of strings based on whitespace.
	return strings.Fields(text)
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		if len(cleanedInput) > 0 {
			command := cleanedInput[0]
			if cmd, exists := commands[command]; exists {
				err := cmd.callback()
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
	callback    func() error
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
