package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocation(name string) (PokemonArea, error) {
	url := baseURL + "/location-area/" + name
	if val, ok := c.cache.Get(url); ok {
		locationsResp := PokemonArea{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return PokemonArea{}, err
		}

		return locationsResp, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonArea{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonArea{}, err
	}

	var locations PokemonArea

	err = json.Unmarshal(body, &locations)
	if err != nil {
		return PokemonArea{}, err
	}
	c.cache.Add(url, body)
	return locations, nil
}
