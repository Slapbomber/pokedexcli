package main

import (
	"time"

	"github.com/Slapbomber/pokedexcli/internal/pokeapi"
)

func main() {

	c := &config{
		commands: getCommands(),
		client:   pokeapi.NewClient(5 * time.Second),
	}

	startRepl(c)
}
