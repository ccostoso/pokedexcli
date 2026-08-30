package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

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

// cleanInput takes a string and returns a slice of strings separated by whitespace. It also removes any leading or trailing whitespace from the input string.
func cleanInput(text string) []string {
	// strings.TrimSpace removes leading and trailing whitespace from the input string.
	text = strings.TrimSpace(text)
	// strings.ToLower converts the input string to lowercase.
	text = strings.ToLower(text)
	// strings.Fields splits the input string into a slice of strings based on whitespace.
	return strings.Fields(text)
}
