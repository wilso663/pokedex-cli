package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type Client struct {
	httpClient	*http.Client
	baseURL			string
	Cache				*Cache

	NextURL			string
	PrevURL			string
}

func NewClient() *Client {
	return &Client {
		httpClient: &http.Client{},
		baseURL: "https://pokeapi.co/api/v2/location-area/",
		Cache: NewCache(),
		NextURL: "",
		PrevURL: "",
	}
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

func (c *Client) FetchLocations(url string) (*LocationAreaResponse, error) {
	if url == "" {
		url = c.baseURL
	}

	data, err := c.get(url)
	if err != nil {
		return nil, err
	}
	var parsed LocationAreaResponse

	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	c.NextURL = parsed.Next
	c.PrevURL = parsed.Previous

	return &parsed, nil
}