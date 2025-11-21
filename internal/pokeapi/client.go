package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"math/rand"
	//"errors"
)

type PokedexEntry struct {
	Name 	string
	Height int
	Weight	int
	Stats []Stats
	Types []Types
}

type Client struct {
	httpClient			*http.Client
	baseLocationURL	string
	basePokemonURL	string
	Cache						Cacher
	NextURL					string
	PrevURL					string
	Pokedex					map[string]PokedexEntry
}

func NewClient() *Client {
	return &Client {
		httpClient: &http.Client{},
		baseLocationURL: "https://pokeapi.co/api/v2/location-area/",
		basePokemonURL: "https://pokeapi.co/api/v2/pokemon/",
		Cache: NewCache(),
		NextURL: "",
		PrevURL: "",
		Pokedex: make(map[string]PokedexEntry),
	}
}

func (c *Client) GetBaseLocationURL() string {
	return c.baseLocationURL
}

func (c *Client) GetBasePokemonURL() string {
	return c.basePokemonURL
}

func (c *Client) get(url string) ([]byte, error) {
	if data, ok := c.Cache.Get(url); ok {
		return data, nil
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	c.Cache.Set(url, body)
	return body, nil
}

func (c *Client) FetchLocations(url string) (*LocationAreasResponse, error) {
	if url == "" {
		url = c.baseLocationURL
	}

	data, err := c.get(url)
	if err != nil {
		return nil, err
	}
	var parsed LocationAreasResponse

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	c.NextURL = parsed.Next
	c.PrevURL = parsed.Previous

	return &parsed, nil
}

func (c *Client) FetchLocation(url string) (*SpecificLocationAreaResponse, error) {
	if url == "" {
		return nil, errors.New("no location name or id given")
	}

	data, err := c.get(url)
	if err != nil {
		return nil, errors.New("invalid explore location given")
	}
	var parsed SpecificLocationAreaResponse

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	return &parsed, nil
}

func (c *Client) FetchPokemon(url string) (*PokemonInfo, error) {
	if url == "" {
		return nil, errors.New("no pokemon name given")
	}

	data, err := c.get(url)
	if err != nil {
		return nil, errors.New("invalid pokemon name given")
	}
	var parsed PokemonInfo
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (c *Client) AttemptCatch(baseExperience int) bool {
	var catchBounds = rand.Intn(255);
	return (baseExperience/2) < catchBounds
}

func (c *Client) AddToPokedex(entry PokedexEntry) bool {
	_, exists := c.Pokedex[entry.Name]
	if exists {
		return false
	} 
	c.Pokedex[entry.Name] = entry
	return true
}
