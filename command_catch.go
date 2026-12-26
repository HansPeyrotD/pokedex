package main

import (
	"errors"
	"fmt"
	"math/rand"

	"github.com/HansPeyrotD/pokedex/internal/pokeapi"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("you must provide a pokemon name")
	}

	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	// Lower base experience makes the Pokemon easier to catch, while retaining
	// a non-zero chance even for high-experience Pokemon.
	catchChance := 10000 / (pokemon.BaseExperience + 100)
	if catchChance < 1 {
		catchChance = 1
	}
	if catchChance > 100 {
		catchChance = 100
	}

	roll := rand.Intn
	if cfg.randomIntn != nil {
		roll = cfg.randomIntn
	}
	if roll(100) >= catchChance {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}

	if cfg.caughtPokemon == nil {
		cfg.caughtPokemon = make(map[string]pokeapi.Pokemon)
	}
	cfg.caughtPokemon[pokemon.Name] = pokemon
	fmt.Printf("%s was caught!\n", pokemon.Name)
	return nil
}
