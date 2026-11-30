package main

import (
	"fmt"
	"slices"
)

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	commands := getCommands()
	var keys []string
	for key := range commands {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	fmt.Println("Usage:")
	fmt.Println()

	for _, key := range keys {
		cmd := commands[key]
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil

}
