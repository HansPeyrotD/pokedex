package main

import (
	"time"

	"github.com/HansPeyrotD/pokedex/internal/pokeapi"
)

func main() {
	cfg := config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5*time.Second, 5*time.Minute),
	}
	startRepl(&cfg)
}
