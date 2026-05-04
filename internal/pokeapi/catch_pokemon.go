package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) CatchPokemon(pokemon string) (RespPokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon

	var pokemonResp RespPokemon
	if data, isCached := c.cache.Get(url); isCached {
		err := json.Unmarshal(data, &pokemonResp)
		if err != nil {
			return RespPokemon{}, fmt.Errorf("error unmarshaling the data: %w", err)
		}
		return pokemonResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespPokemon{}, fmt.Errorf("error creating the request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespPokemon{}, fmt.Errorf("error with the request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespPokemon{}, fmt.Errorf("error readinf the data: %w", err)
	}

	err = json.Unmarshal(data, &pokemonResp)
	if err != nil {
		return RespPokemon{}, fmt.Errorf("error unmarshaling the data: %w", err)
	}

	c.cache.Add(url, data)

	return pokemonResp, nil
}
