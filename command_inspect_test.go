package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/HansPeyrotD/pokedex/internal/pokeapi"
)

func TestCommandInspect(t *testing.T) {
	output, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	oldStdout := os.Stdout
	os.Stdout = outputWriter
	defer func() { os.Stdout = oldStdout }()

	var hp, attack pokeapi.PokemonStat
	hp.BaseStat, hp.Stat.Name = 40, "hp"
	attack.BaseStat, attack.Stat.Name = 45, "attack"
	var firstType, secondType pokeapi.PokemonType
	firstType.Type.Name, secondType.Type.Name = "normal", "flying"
	cfg := config{caughtPokemon: map[string]pokeapi.Pokemon{
		"pidgey": {
			Name: "pidgey", Height: 3, Weight: 18,
			Stats: []pokeapi.PokemonStat{hp, attack},
			Types: []pokeapi.PokemonType{firstType, secondType},
		},
	}}

	if err := commandInspect(&cfg, "missing"); err != nil {
		t.Fatal(err)
	}
	if err := commandInspect(&cfg, "pidgey"); err != nil {
		t.Fatal(err)
	}
	outputWriter.Close()
	printed, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	got := string(printed)
	for _, want := range []string{
		"you have not caught that pokemon",
		"Name: pidgey\nHeight: 3\nWeight: 18\nStats:\n",
		"  -hp: 40\n",
		"  -attack: 45\n",
		"Types:\n  - normal\n  - flying\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q: %q", want, got)
		}
	}
}

func TestCommandInspectRequiresPokemonName(t *testing.T) {
	err := commandInspect(&config{}, nil...)
	if err == nil || err.Error() != "you must provide a pokemon name" {
		t.Fatalf("error = %v, want missing-name error", err)
	}
}
