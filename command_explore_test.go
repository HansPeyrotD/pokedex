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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestExploreREPLAndCache(t *testing.T) {
	requests := 0
	originalTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.Method != http.MethodGet || req.URL.String() != "https://pokeapi.co/api/v2/location-area/pastoria-city-area" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"name":"pastoria-city-area","pokemon_encounters":[{"pokemon":{"name":"tentacool"}},{"pokemon":{"name":"magikarp"}}]}`)),
			Header:     make(http.Header),
		}, nil
	})
	defer func() { http.DefaultTransport = originalTransport }()

	input, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if _, err := io.WriteString(inputWriter, "explore\nexplore Pastoria-City-Area\nexplore pastoria-city-area\n"); err != nil {
		t.Fatal(err)
	}
	inputWriter.Close()
	output, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	oldStdin, oldStdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = input, outputWriter
	defer func() { os.Stdin, os.Stdout = oldStdin, oldStdout }()

	cfg := config{
		commands:      getCommands(),
		pokeapiClient: pokeapi.NewClient(time.Second, time.Minute),
	}
	startRepl(&cfg)
	outputWriter.Close()
	printed, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	got := string(printed)
	if !strings.Contains(got, "you must provide a location area name") {
		t.Errorf("missing argument error not printed: %q", got)
	}
	for _, want := range []string{"Exploring pastoria-city-area...", "Found Pokemon:", " - tentacool", " - magikarp"} {
		if count := strings.Count(got, want); count != 2 {
			t.Errorf("%q printed %d times, want 2; output: %q", want, count, got)
		}
	}
	if requests != 1 {
		t.Errorf("made %d API requests, want 1", requests)
	}
}
