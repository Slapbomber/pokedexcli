package main

import (
	"fmt"
	"slices"
)

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	var keys []string
	for key := range cfg.commands {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	fmt.Println("Usage:")
	fmt.Println()

	for _, key := range keys {
		cmd := cfg.commands[key]
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil

}
