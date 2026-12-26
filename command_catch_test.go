package main

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/HansPeyrotD/pokedex/internal/pokeapi"
)

func TestCommandCatchEscapeThenCatch(t *testing.T) {
	requests := 0
	originalTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.Method != http.MethodGet || req.URL.String() != "https://pokeapi.co/api/v2/pokemon/pikachu" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"name":"pikachu","base_experience":100,"height":4,"weight":60,"stats":[{"base_stat":35,"stat":{"name":"hp"}}],"types":[{"type":{"name":"electric"}}]}`)),
			Header:     make(http.Header),
		}, nil
	})
	defer func() { http.DefaultTransport = originalTransport }()

	output, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	oldStdout := os.Stdout
	os.Stdout = outputWriter
	defer func() { os.Stdout = oldStdout }()

	rolls := []int{99, 0}
	cfg := config{
		pokeapiClient: pokeapi.NewClient(time.Second, time.Minute),
		randomIntn: func(max int) int {
			if max != 100 {
				t.Errorf("random bound = %d, want 100", max)
			}
			roll := rolls[0]
			rolls = rolls[1:]
			return roll
		},
	}

	if err := commandCatch(&cfg, "pikachu"); err != nil {
		t.Fatal(err)
	}
	if err := commandCatch(&cfg, "pikachu"); err != nil {
		t.Fatal(err)
	}
	outputWriter.Close()
	printed, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	want := "Throwing a Pokeball at pikachu...\npikachu escaped!\n" +
		"Throwing a Pokeball at pikachu...\npikachu was caught!\n"
	if got := string(printed); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
	if requests != 1 {
		t.Errorf("made %d API requests, want 1 (cached response)", requests)
	}
	if pokemon, ok := cfg.caughtPokemon["pikachu"]; !ok || pokemon.BaseExperience != 100 || pokemon.Height != 4 || pokemon.Weight != 60 || len(pokemon.Stats) != 1 || len(pokemon.Types) != 1 {
		t.Errorf("caught Pokemon not stored correctly: %#v", cfg.caughtPokemon)
	}
}

func TestCommandCatchRequiresPokemonName(t *testing.T) {
	err := commandCatch(&config{}, nil...)
	if err == nil || err.Error() != "you must provide a pokemon name" {
		t.Fatalf("error = %v, want missing-name error", err)
	}
}
