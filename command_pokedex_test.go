package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/HansPeyrotD/pokedex/internal/pokeapi"
)

func TestCommandPokedex(t *testing.T) {
	output, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	oldStdout := os.Stdout
	os.Stdout = outputWriter
	defer func() { os.Stdout = oldStdout }()

	cfg := config{caughtPokemon: map[string]pokeapi.Pokemon{
		"pidgey":   {Name: "pidgey"},
		"caterpie": {Name: "caterpie"},
	}}
	if err := commandPokedex(&cfg); err != nil {
		t.Fatal(err)
	}
	outputWriter.Close()
	printed, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	got := string(printed)
	if !strings.HasPrefix(got, "Your Pokedex:\n") {
		t.Fatalf("output = %q, missing Pokedex heading", got)
	}
	for _, name := range []string{"pidgey", "caterpie"} {
		if !strings.Contains(got, " - "+name+"\n") {
			t.Errorf("output = %q, missing Pokemon %q", got, name)
		}
	}
}

func TestCommandPokedexEmpty(t *testing.T) {
	output, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	oldStdout := os.Stdout
	os.Stdout = outputWriter
	defer func() { os.Stdout = oldStdout }()

	if err := commandPokedex(&config{}); err != nil {
		t.Fatal(err)
	}
	outputWriter.Close()
	printed, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(printed), "Your Pokedex:\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
