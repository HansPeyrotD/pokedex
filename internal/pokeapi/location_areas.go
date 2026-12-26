package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationAreasResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaResponse struct {
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func (c *Client) getAndCache(endpoint string) ([]byte, error) {
	if cachedData, ok := c.cache.Get(endpoint); ok {
		return cachedData, nil
	}

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Validate JSON before caching so bad payloads aren't stored.
	if !json.Valid(body) {
		return nil, fmt.Errorf("invalid JSON response from %s", endpoint)
	}

	c.cache.Add(endpoint, body)
	return body, nil
}

func (c *Client) ListLocationAreas(pageURL *string) (LocationAreasResponse, error) {
	endpoint := baseURL + "/location-area"
	if pageURL != nil {
		endpoint = *pageURL
	}

	body, err := c.getAndCache(endpoint)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	var locationsResp LocationAreasResponse
	if err := json.Unmarshal(body, &locationsResp); err != nil {
		return LocationAreasResponse{}, err
	}

	return locationsResp, nil
}

func (c *Client) GetLocationArea(areaName string) (LocationAreaResponse, error) {
	endpoint := baseURL + "/location-area/" + areaName

	body, err := c.getAndCache(endpoint)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	var areaResp LocationAreaResponse
	if err := json.Unmarshal(body, &areaResp); err != nil {
		return LocationAreaResponse{}, err
	}

	return areaResp, nil
}
