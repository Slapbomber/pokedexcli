package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Slapbomber/pokedexcli/internal/pokeapi"
)

func cleanInput(text string) []string {

	cleanedInput := strings.Fields(strings.ToLower(text))

	return cleanedInput
}

type config struct {
	commands    map[string]cliCommand
	nextURL     *string
	previousURL *string
	client      pokeapi.Client
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Navigate forward in the world map",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Return to previous location",
			callback:    commandMapb,
		},
	}

	return commands
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleanText := cleanInput(text)
		if len(cleanText) == 0 {
			continue
		}
		commandName := cleanText[0]
		command, exists := cfg.commands[commandName]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg); err != nil {
			fmt.Println(err)
		}
	}
}
